package hubweb

import (
	"crypto/ed25519"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"mpn/internal/approval"
	"mpn/internal/fleet"
	"mpn/internal/webauth"
)

const ownerPassword = "owner-password-123"

func newServer(t *testing.T) (*Server, *httptest.Server) {
	t.Helper()
	dir := t.TempDir()
	st, err := fleet.OpenHubStore(filepath.Join(dir, "hub.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	hash, _ := webauth.Hash(ownerPassword)
	if err := webauth.SaveAccount(filepath.Join(dir, AccountFile), webauth.Account{User: "owner", Hash: hash}, -1, -1); err != nil {
		t.Fatal(err)
	}
	s := New(&fleet.Hub{Store: st}, dir)
	s.Log = nil
	srv := httptest.NewTLSServer(s.Handler())
	t.Cleanup(srv.Close)
	return s, srv
}

type browser struct {
	t    *testing.T
	c    *http.Client
	base string
	csrf string
}

type cookieTransport struct {
	inner http.RoundTripper
	jar   map[string]*http.Cookie
}

func (ct *cookieTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	for _, c := range ct.jar {
		r.AddCookie(c)
	}
	resp, err := ct.inner.RoundTrip(r)
	if err == nil {
		for _, c := range resp.Cookies() {
			if c.MaxAge < 0 {
				delete(ct.jar, c.Name)
			} else {
				ct.jar[c.Name] = c
			}
		}
	}
	return resp, err
}

func newBrowser(t *testing.T, srv *httptest.Server) *browser {
	base := srv.Client()
	c := &http.Client{
		Transport:     &cookieTransport{inner: base.Transport, jar: map[string]*http.Cookie{}},
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
	return &browser{t: t, c: c, base: srv.URL}
}

func (b *browser) login() {
	b.t.Helper()
	resp, err := b.c.PostForm(b.base+"/login", url.Values{"user": {"owner"}, "password": {ownerPassword}})
	if err != nil || resp.StatusCode != http.StatusSeeOther {
		b.t.Fatalf("login: %v %v", resp, err)
	}
	resp, err = b.c.Get(b.base + "/")
	if err != nil || resp.StatusCode != 200 {
		b.t.Fatalf("home: %v %v", resp, err)
	}
	raw, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	body := string(raw)
	const marker = `name="csrf" content="`
	i := strings.Index(body, marker)
	if i < 0 {
		b.t.Fatalf("no csrf token in the page: %s", body)
	}
	body = body[i+len(marker):]
	b.csrf = body[:strings.Index(body, `"`)]
}

func TestPagesNeedASession(t *testing.T) {
	_, srv := newServer(t)
	b := newBrowser(t, srv)
	for _, p := range []string{"/", "/jobs", "/n/abcdefgh12345678", "/n/abcdefgh12345678/job/x"} {
		resp, err := b.c.Get(b.base + p)
		if err != nil || resp.StatusCode != http.StatusSeeOther || resp.Header.Get("Location") != "/login" {
			t.Errorf("%s without a session: %v %v", p, resp, err)
		}
	}
	resp, err := b.c.Post(b.base+"/n/abcdefgh12345678/ops", "application/x-www-form-urlencoded", strings.NewReader("op=site.remove"))
	if err != nil || resp.StatusCode != http.StatusUnauthorized {
		t.Errorf("a write without a session: %v %v", resp, err)
	}
}

func TestAWrongPasswordIsRefusedAndThrottled(t *testing.T) {
	_, srv := newServer(t)
	b := newBrowser(t, srv)
	for i := 0; i < 5; i++ {
		resp, _ := b.c.PostForm(b.base+"/login", url.Values{"user": {"owner"}, "password": {"wrong-password-1"}})
		if resp.StatusCode != http.StatusUnauthorized {
			t.Fatalf("attempt %d: %d", i, resp.StatusCode)
		}
	}
	resp, _ := b.c.PostForm(b.base+"/login", url.Values{"user": {"owner"}, "password": {"wrong-password-1"}})
	resp2, _ := b.c.PostForm(b.base+"/login", url.Values{"user": {"owner"}, "password": {ownerPassword}})
	if resp.StatusCode != http.StatusUnauthorized && resp.StatusCode != http.StatusTooManyRequests {
		t.Errorf("after five failures: %d", resp.StatusCode)
	}
	if resp2.StatusCode != http.StatusTooManyRequests {
		t.Errorf("the right password during a lock must wait too: %d", resp2.StatusCode)
	}
}

func activeNode(t *testing.T, st *fleet.HubStore, label string) string {
	t.Helper()
	id, secret, err := st.NewEnrollment(label, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if err := st.ConsumeEnrollment(secret, id, time.Now()); err != nil {
		t.Fatal(err)
	}
	if err := st.SetNodeState(id, "active", time.Now()); err != nil {
		t.Fatal(err)
	}
	return id
}

func TestAWriteNeedsTheCSRFTokenAndTheRightOrigin(t *testing.T) {
	s, srv := newServer(t)
	node, _, err := s.Hub.Store.NewEnrollment("a", time.Now())
	if err != nil {
		t.Fatal(err)
	}
	b := newBrowser(t, srv)
	b.login()
	post := func(csrf, origin string) int {
		req, _ := http.NewRequest("POST", b.base+"/n/"+node+"/ops", strings.NewReader("op=site.apply&site=blog"))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		if csrf != "" {
			req.Header.Set("X-CSRF", csrf)
		}
		if origin != "" {
			req.Header.Set("Origin", origin)
		}
		resp, err := b.c.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		return resp.StatusCode
	}
	if c := post("", ""); c != http.StatusForbidden {
		t.Errorf("no token: %d", c)
	}
	if c := post("wrong", ""); c != http.StatusForbidden {
		t.Errorf("wrong token: %d", c)
	}
	if c := post(b.csrf, "https://evil.example"); c != http.StatusForbidden {
		t.Errorf("another origin: %d", c)
	}
	// The right token and origin get as far as the machine, which is only pending here, so the pages do not know it.
	if c := post(b.csrf, b.base); c != http.StatusNotFound {
		t.Errorf("a pending machine is not on the pages: %d", c)
	}
}

func TestAJobOfAnotherMachineIsNotFound(t *testing.T) {
	s, srv := newServer(t)
	store := s.Hub.Store
	a, other := activeNode(t, store, "a"), activeNode(t, store, "b")
	job := fleet.Job{ID: fleet.NewID(), Node: a, Op: "site.apply", Request: `{"op":"site.apply"}`}
	if err := store.AddJob(job, time.Now()); err != nil {
		t.Fatal(err)
	}
	br := newBrowser(t, srv)
	br.login()
	get := func(p string) int {
		resp, err := br.c.Get(br.base + p)
		if err != nil {
			t.Fatal(err)
		}
		return resp.StatusCode
	}
	if c := get("/n/" + a + "/job/" + job.ID); c != 200 {
		t.Errorf("its own machine: %d", c)
	}
	if c := get("/n/" + other + "/job/" + job.ID); c != 404 {
		t.Errorf("the page of the job through another machine: %d", c)
	}
	if c := get("/n/" + other + "/job/" + job.ID + "/state"); c != 404 {
		t.Errorf("the state of the job through another machine: %d", c)
	}
}

func TestOnlyAPreparedRequestCanBeApprovedAndOnlyOnce(t *testing.T) {
	s, srv := newServer(t)
	id := activeNode(t, s.Hub.Store, "a")
	br := newBrowser(t, srv)
	br.login()
	approve := func(job string) int {
		body, _ := json.Marshal(map[string]string{"job": job, "key": "k", "nonce": "n", "sig": "s"})
		req, _ := http.NewRequest("POST", br.base+"/n/"+id+"/approve", strings.NewReader(string(body)))
		req.Header.Set("X-CSRF", br.csrf)
		resp, err := br.c.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		return resp.StatusCode
	}
	if c := approve(fleet.NewID()); c != http.StatusConflict {
		t.Errorf("an approval for a request nobody prepared: %d", c)
	}
	s.remember("job1", pendingOp{node: "other-machine-id", request: []byte(`{}`), expires: time.Now().Add(time.Minute)})
	if c := approve("job1"); c != http.StatusConflict {
		t.Errorf("a request prepared for another machine: %d", c)
	}
	s.remember("job2", pendingOp{node: id, request: []byte(`{"op":"site.remove","site":"x"}`), expires: time.Now().Add(-time.Second)})
	if c := approve("job2"); c != http.StatusConflict {
		t.Errorf("an expired request: %d", c)
	}
}

func TestOnlyTheOperationsOfTheListCanBeBuilt(t *testing.T) {
	try := func(form string) error {
		r, _ := http.NewRequest("POST", "/", strings.NewReader(form))
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		_, err := build(r)
		return err
	}
	for _, bad := range []string{"op=site.access&site=a", "op=db.passwd&site=a", "op=site.remove&site=../x", "op=site.remove", "op=backup.prune&site=a&keep=0", "op=backup.prune&site=a&keep=x", "op=panel.update"} {
		if try(bad) == nil {
			t.Errorf("%q must be refused", bad)
		}
	}
	for _, good := range []string{"op=site.apply&site=blog", "op=backup.create&site=blog", "op=backup.prune&site=blog&keep=7", "op=site.remove&site=blog&purge=1"} {
		if err := try(good); err != nil {
			t.Errorf("%q: %v", good, err)
		}
	}
}

func TestTheStaticFilesAreTheOnesEmbedded(t *testing.T) {
	_, srv := newServer(t)
	c := srv.Client()
	for _, f := range []string{"hub.js", "hub.css", "signing.js", "argon2.umd.min.js"} {
		resp, err := c.Get(srv.URL + "/assets/" + f)
		if err != nil || resp.StatusCode != 200 {
			t.Errorf("%s: %v %v", f, resp, err)
		}
	}
	if resp, _ := c.Get(srv.URL + "/assets/argon2.LICENSE"); resp.StatusCode != 404 {
		t.Errorf("only scripts and styles are served: %d", resp.StatusCode)
	}
	if resp, _ := c.Get(srv.URL + "/assets/..%2fserver.go"); resp.StatusCode == 200 {
		t.Error("a path outside the folder")
	}
	resp, _ := c.Get(srv.URL + "/login")
	if csp := resp.Header.Get("Content-Security-Policy"); !strings.Contains(csp, "default-src 'none'") || strings.Contains(csp, "unsafe-inline") {
		t.Errorf("policy: %q", csp)
	}
}

// The signature made by the script of the page is the one a machine accepts: the browser side and internal/approval agree byte for
// byte. This runs the real script in Node (WebCrypto, and the same Argon2id the page loads) and checks its answer with Go.
func TestTheBrowserScriptSignsWhatAMachineAccepts(t *testing.T) {
	nodeBin, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node is not installed")
	}
	pass := []byte("a long approval passphrase")
	sealed, pub, err := approval.NewSealedKey(pass, approval.MinParams())
	if err != nil {
		t.Fatal(err)
	}
	node, nonce, job := "adfea9202af236b14eb02f23cd66eac8", "nonce-from-the-machine", "job1234567890abcdef"
	request := `{"op":"site.remove","site":"shop"}`

	dir := t.TempDir()
	sb, _ := json.Marshal(sealed)
	script := `
const fs = require("fs");
const hw = require(process.argv[2]);
const sg = require(process.argv[3]);
const sealed = JSON.parse(fs.readFileSync(process.argv[4], "utf8"));
const req = new TextEncoder().encode(process.argv[8]);
(async () => {
  try {
    console.log(await sg.sign(sealed, process.argv[5], process.argv[6], process.argv[7], process.argv[9], req, hw.argon2id));
  } catch (e) { console.log("ERR " + e.message + (e.wrongPassphrase ? " wrong" : "")); }
})();`
	if err := os.WriteFile(filepath.Join(dir, "run.js"), []byte(script), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "sealed.json"), sb, 0o600); err != nil {
		t.Fatal(err)
	}
	abs := func(p string) string { a, _ := filepath.Abs(p); return a }
	run := func(passphrase string) string {
		cmd := exec.Command(nodeBin, filepath.Join(dir, "run.js"), abs("assets/argon2.umd.min.js"), abs("assets/signing.js"),
			filepath.Join(dir, "sealed.json"), passphrase, node, nonce, request, job)
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("node: %v\n%s", err, out)
		}
		return strings.TrimSpace(string(out))
	}
	sig := run(string(pass))
	if strings.HasPrefix(sig, "ERR") {
		t.Fatal(sig)
	}
	tb, _ := json.Marshal(approval.TrustFile{Version: 1, Node: node, Keys: []approval.Key{{Role: approval.RoleOwner, Pub: base64.StdEncoding.EncodeToString(pub)}}})
	trust, err := approval.ParseTrust(tb)
	if err != nil {
		t.Fatal(err)
	}
	a := approval.Approval{Key: approval.KeyID(ed25519.PublicKey(pub)), Nonce: nonce, Sig: sig}
	if _, err := trust.Verify(a, job, []byte(request)); err != nil {
		t.Fatalf("the machine refuses the signature of the page: %v", err)
	}
	if _, err := trust.Verify(a, job, []byte(`{"op":"site.remove","site":"other"}`)); err == nil {
		t.Error("the signature must not cover another request")
	}
	if got := run("not the passphrase"); !strings.Contains(got, "wrong") {
		t.Errorf("a wrong passphrase: %q", got)
	}
}
