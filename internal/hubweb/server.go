// Package hubweb is the web page of the hub of a fleet (docs/rfc/001-multi-vps-hybrid.md, stage 4). It listens on a port of its own, so
// the endpoint of the agents is not widened, and it shows the machines, runs the operations a machine allows, and carries the
// approval of the owner: the passphrase of the approval key never reaches this program, the browser signs (assets/signing.js).
//
// The beta has one account, the owner's. It is made on the hub with "mpn fleet hub user", never by a page, so nobody can claim an
// empty hub by being first.
package hubweb

import (
	"context"
	"crypto/rand"
	"embed"
	"encoding/hex"
	"errors"
	"html/template"
	"log"
	"net"
	"net/http"
	"path/filepath"
	"strconv"
	"sync"
	"time"

	"mpn/internal/approval"
	"mpn/internal/fleet"
	"mpn/internal/webauth"
)

//go:embed templates/*.html
var tplFS embed.FS

//go:embed assets/*
var assetFS embed.FS

// AccountFile is the name of the owner's account in the folder of the hub.
const AccountFile = "web-account.json"

// Server is the web page. Make one with New.
type Server struct {
	Hub      *fleet.Hub
	Dir      string // folder of the hub: the account is kept there
	Sessions *webauth.Sessions
	Throttle *webauth.Throttle
	Log      *log.Logger
	Now      func() time.Time

	accountMu sync.Mutex
	mu        sync.Mutex
	twofa     map[string]pending2FA
	ops       map[string]pendingOp
	pages     map[string]*template.Template
}

type pending2FA struct {
	user    string
	long    bool
	expires time.Time
}

// pendingOp is a request that was prepared for a person to sign: what the browser signs is exactly these bytes, and the approval is
// accepted for this machine and this job only.
type pendingOp struct {
	node    string
	request []byte
	expires time.Time
}

// New makes the server for a hub whose files are in dir.
func New(h *fleet.Hub, dir string) *Server {
	s := &Server{Hub: h, Dir: dir, Sessions: webauth.NewSessions(30*time.Minute, 12*time.Hour, 20), Throttle: webauth.NewThrottle(),
		Log: log.Default(), Now: time.Now, twofa: map[string]pending2FA{}, ops: map[string]pendingOp{}, pages: map[string]*template.Template{}}
	funcs := template.FuncMap{"when": when, "ago": s.ago, "short": short}
	for _, name := range []string{"login", "servers", "node", "jobs", "job"} {
		s.pages[name] = template.Must(template.New("base.html").Funcs(funcs).ParseFS(tplFS, "templates/base.html", "templates/"+name+".html"))
	}
	return s
}

func (s *Server) logf(format string, a ...any) {
	if s.Log != nil {
		s.Log.Printf(format, a...)
	}
}

// Handler routes the pages.
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /assets/{file}", s.asset)
	mux.HandleFunc("GET /login", s.loginPage)
	mux.HandleFunc("POST /login", s.login)
	mux.HandleFunc("POST /login/2fa", s.login2FA)
	mux.HandleFunc("POST /logout", s.guard(s.logout))
	mux.HandleFunc("GET /{$}", s.guard(s.servers))
	mux.HandleFunc("GET /jobs", s.guard(s.jobs))
	mux.HandleFunc("GET /n/{node}", s.guard(s.nodePage))
	mux.HandleFunc("GET /n/{node}/read", s.guard(s.read))
	mux.HandleFunc("POST /n/{node}/ops", s.guard(s.runOp))
	mux.HandleFunc("POST /n/{node}/approve", s.guard(s.approve))
	mux.HandleFunc("GET /n/{node}/job/{job}", s.guard(s.jobPage))
	mux.HandleFunc("GET /n/{node}/job/{job}/state", s.guard(s.jobState))
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) { http.NotFound(w, r) })
	return s.headers(mux)
}

// The policy lets the page load its own files only. 'wasm-unsafe-eval' is for the WebAssembly of Argon2id; it does not allow eval.
const csp = "default-src 'none'; script-src 'self' 'wasm-unsafe-eval'; style-src 'self'; img-src 'self'; connect-src 'self'; " +
	"form-action 'self'; base-uri 'none'; frame-ancestors 'none'"

func (s *Server) headers(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("Content-Security-Policy", csp)
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("X-Frame-Options", "DENY")
		h.Set("Referrer-Policy", "same-origin")
		h.Set("Cache-Control", "no-store")
		h.Set("Strict-Transport-Security", "max-age=31536000")
		next.ServeHTTP(w, r)
	})
}

const cookieName = "mpn_hub"

type handler func(w http.ResponseWriter, r *http.Request, ss webauth.Session)

// guard lets a request through when it comes with a session; one that changes something needs the CSRF token of the session as well,
// and an Origin that is this page.
func (s *Server) guard(h handler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		c, err := r.Cookie(cookieName)
		var ss webauth.Session
		ok := false
		if err == nil {
			ss, ok = s.Sessions.Get(c.Value)
		}
		if !ok {
			if r.Method == http.MethodGet {
				http.Redirect(w, r, "/login", http.StatusSeeOther)
			} else {
				http.Error(w, "sign in first", http.StatusUnauthorized)
			}
			return
		}
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			if o := r.Header.Get("Origin"); o != "" && !sameHost(o, r.Host) {
				http.Error(w, "wrong origin", http.StatusForbidden)
				return
			}
			got := r.Header.Get("X-CSRF")
			if got == "" {
				got = r.PostFormValue("csrf")
			}
			if !s.Sessions.CheckCSRF(c.Value, got) {
				http.Error(w, "the page is out of date; reload it", http.StatusForbidden)
				return
			}
		}
		h(w, r, ss)
	}
}

func sameHost(origin, host string) bool {
	i := len("https://")
	if len(origin) > i && origin[:i] == "https://" {
		return origin[i:] == host
	}
	return false
}

func (s *Server) asset(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("file")
	b, err := assetFS.ReadFile("assets/" + name)
	if err != nil || name == "" {
		http.NotFound(w, r)
		return
	}
	switch filepath.Ext(name) {
	case ".js":
		w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
	case ".css":
		w.Header().Set("Content-Type", "text/css; charset=utf-8")
	default:
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Cache-Control", "public, max-age=3600")
	_, _ = w.Write(b)
}

// view is what every page gets.
type view struct {
	Title string
	User  string
	CSRF  string
	Error string
	Data  any
}

func (s *Server) render(w http.ResponseWriter, status int, page string, v view) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	if err := s.pages[page].ExecuteTemplate(w, "base.html", v); err != nil {
		s.logf("hub page %s: %v", page, err)
	}
}

func (s *Server) view(ss webauth.Session, title string, data any) view {
	return view{Title: title, User: ss.User, CSRF: ss.CSRF, Data: data}
}

func (s *Server) accountPath() string { return filepath.Join(s.Dir, AccountFile) }

func clientKey(r *http.Request) string {
	if h, _, err := net.SplitHostPort(r.RemoteAddr); err == nil {
		return h
	}
	return r.RemoteAddr
}

func (s *Server) loginPage(w http.ResponseWriter, r *http.Request) {
	s.render(w, http.StatusOK, "login", view{Title: "Sign in"})
}

func (s *Server) login(w http.ResponseWriter, r *http.Request) {
	key := clientKey(r)
	locked := func(d time.Duration) {
		w.Header().Set("Retry-After", strconv.Itoa(int(d.Seconds())+1))
		s.render(w, http.StatusTooManyRequests, "login", view{Title: "Sign in", Error: "Too many attempts. Try again in " + strconv.Itoa(int(d.Seconds())+1) + " seconds."})
	}
	release, d := s.Throttle.Admit(key)
	if d > 0 {
		locked(d)
		return
	}
	defer release()
	user, pw := r.PostFormValue("user"), r.PostFormValue("password")
	acct, err := webauth.LoadAccount(s.accountPath())
	good := false
	if err == nil && len(user) <= 64 && len(pw) <= 256 {
		var busy error
		good, busy = acct.CheckLimited(user, pw)
		if busy != nil {
			locked(2 * time.Second)
			return
		}
	} else {
		// No account, or an absurd input: the check still costs the time of one, so the answer does not tell which it was.
		_, _ = webauth.Account{}.CheckLimited("", "")
	}
	if !good {
		s.Throttle.Fail(key)
		s.logf("hub login failed from %s", key)
		s.render(w, http.StatusUnauthorized, "login", view{Title: "Sign in", Error: "The name or the password is wrong."})
		return
	}
	long := r.PostFormValue("remember") == "1"
	if acct.TOTP != "" {
		tok := s.newPending2FA(acct.User, long)
		s.render(w, http.StatusOK, "login", view{Title: "Sign in", Data: tok})
		return
	}
	s.Throttle.Reset(key)
	s.start(w, r, acct.User, long)
}

func (s *Server) newPending2FA(user string, long bool) string {
	b := make([]byte, 24)
	_, _ = rand.Read(b)
	tok := hex.EncodeToString(b)
	s.mu.Lock()
	defer s.mu.Unlock()
	now := s.Now()
	for k, p := range s.twofa {
		if now.After(p.expires) {
			delete(s.twofa, k)
		}
	}
	s.twofa[tok] = pending2FA{user: user, long: long, expires: now.Add(5 * time.Minute)}
	return tok
}

func (s *Server) login2FA(w http.ResponseWriter, r *http.Request) {
	key := clientKey(r)
	release, d := s.Throttle.Admit(key)
	if d > 0 {
		w.Header().Set("Retry-After", strconv.Itoa(int(d.Seconds())+1))
		s.render(w, http.StatusTooManyRequests, "login", view{Title: "Sign in", Error: "Too many attempts."})
		return
	}
	defer release()
	tok := r.PostFormValue("pending")
	s.mu.Lock()
	p, ok := s.twofa[tok]
	s.mu.Unlock()
	if !ok || s.Now().After(p.expires) {
		s.render(w, http.StatusUnauthorized, "login", view{Title: "Sign in", Error: "The sign-in took too long. Start again."})
		return
	}
	s.accountMu.Lock()
	defer s.accountMu.Unlock()
	acct, err := webauth.LoadAccount(s.accountPath())
	if err != nil || acct.User != p.user || acct.TOTP == "" {
		s.render(w, http.StatusUnauthorized, "login", view{Title: "Sign in", Error: "Sign in again."})
		return
	}
	step, good := webauth.VerifyTOTP(acct.TOTP, r.PostFormValue("code"), s.Now(), acct.TOTPStep)
	if !good {
		s.Throttle.Fail(key)
		s.logf("hub login failed from %s", key)
		s.render(w, http.StatusUnauthorized, "login", view{Title: "Sign in", Error: "The code is wrong.", Data: tok})
		return
	}
	acct.TOTPStep = step
	if err := webauth.SaveAccount(s.accountPath(), acct, -1, -1); err != nil {
		s.logf("hub: the account could not be saved: %v", err)
		s.render(w, http.StatusInternalServerError, "login", view{Title: "Sign in", Error: "The sign-in could not be completed."})
		return
	}
	s.mu.Lock()
	delete(s.twofa, tok)
	s.mu.Unlock()
	s.Throttle.Reset(key)
	s.start(w, r, acct.User, p.long)
}

func (s *Server) start(w http.ResponseWriter, r *http.Request, user string, long bool) {
	if c, err := r.Cookie(cookieName); err == nil {
		s.Sessions.Delete(c.Value)
	}
	tok, sess := s.Sessions.Create(user, long)
	c := &http.Cookie{Name: cookieName, Value: tok, Path: "/", HttpOnly: true, Secure: true, SameSite: http.SameSiteStrictMode}
	if d := s.Sessions.Lifetime(sess); d > 0 {
		c.MaxAge = int(d.Seconds())
	}
	http.SetCookie(w, c)
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (s *Server) logout(w http.ResponseWriter, r *http.Request, ss webauth.Session) {
	if c, err := r.Cookie(cookieName); err == nil {
		s.Sessions.Delete(c.Value)
	}
	http.SetCookie(w, &http.Cookie{Name: cookieName, Value: "", Path: "/", MaxAge: -1, HttpOnly: true, Secure: true, SameSite: http.SameSiteStrictMode})
	http.Redirect(w, r, "/login", http.StatusSeeOther)
}

// KeyID is the id of the public key inside a sealed key, as the machines name it.
func KeyID(sealed approval.SealedKey) (string, error) {
	pub, err := sealed.PublicKey()
	if err != nil {
		return "", errors.New("the sealed key is damaged")
	}
	return approval.KeyID(pub), nil
}

// bg is the context of work that must outlive a request: a job goes on after the page that started it has been answered.
func bg() context.Context { return context.Background() }
