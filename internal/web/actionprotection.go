package web

import (
	"io"
	"log"
	"mime"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"sync"
	"time"

	"mpn/internal/site"
	"mpn/internal/webauth"
)

// A policy is an opt-in list of operations, not a new source of authorization.
// Every listed route still passes the normal access rules and CSRF check.
type actionGroupDef struct {
	ID     string
	Routes []string
}

var actionGroups = []actionGroupDef{
	{"site_create", []string{"POST /sites/add"}},
	{"site_delete", []string{"POST /sites/remove"}},
	{"site_kind", []string{"POST /sites/{name}/kind"}},
	{"site_extensions", []string{"POST /sites/{name}/extensions"}},
	{"db_delete", []string{"POST /databases/remove", "POST /databases/sqlite/remove", "POST /databases/sqlite/delete-rows", "POST /databases/sqlite/drop-schema"}},
	{"db_edit", []string{"POST /databases/sqlite/edit", "POST /databases/sqlite/update-row", "POST /databases/sqlite/schema", "POST /databases/sqlite/insert-rows"}},
 {"db_password", []string{"POST /databases/passwd"}},
	{"backup_restore", []string{"POST /backups/restore"}},
	{"vhost", []string{"POST /sites/{name}/vhost", "POST /sites/{name}/vhost/reset", "POST /sites/apply"}},
	{"terminal", []string{"POST /sites/{name}/terminal/authorize"}},
	{"ssh", []string{"POST /sites/{name}/ssh/enable", "POST /sites/{name}/ssh/reset", "POST /sites/{name}/ssh/disable", "POST /sites/{name}/ssh/panelkey"}},
	{"users", []string{"POST /users/create", "POST /users/sites", "POST /users/password", "POST /users/disable", "POST /users/enable", "POST /users/remove", "POST /users/2fa-off", "POST /users/pma"}},
	{"password", []string{"POST /settings/password"}},
	{"security", []string{"POST /firewall/enable", "POST /firewall/disable", "POST /firewall/add", "POST /firewall/block", "POST /firewall/{id}/delete", "POST /firewall/port", "POST /firewall/port/finish", "POST /firewall/port/cancel", "POST /security/waf", "POST /security/f2b", "POST /security/unban", "POST /security/scan/on", "POST /security/scan/ignore", "POST /security/cloudflare", "POST /security/panel-ssl/letsencrypt", "POST /security/panel-ssl/custom", "POST /security/panel-ssl/off", "POST /security/panel-proxy/host", "POST /security/panel-proxy/tunnel-ip"}},
	{"services", []string{"POST /services/{key}/{action}", "POST /services/database/settings", "POST /email/enable", "POST /email/disable"}},
	{"update", []string{"POST /update", "POST /settings/update"}},
	{"uninstall", []string{"POST /uninstall"}},
}

func actionGroup(r *http.Request) string {
	for _, g := range actionGroups {
		if slices.Contains(g.Routes, r.Pattern) {
			return g.ID
		}
	}
	return ""
}

type actionChoice struct {
	ID string
	On bool
}

func (s *Server) actionChoices(sa settingsAccount) []actionChoice {
	var out []actionChoice
	if sa.delegated {
		if u, ok := s.delegatedUser(sa.user.Name); ok {
			sa.user.Sites = u.Sites
		} else {
			sa.user.Sites = nil
		}
	}
	for _, g := range actionGroups {
		available := false
		for _, pattern := range g.Routes {
			rl := accessRules[pattern]
			if sa.delegated && rl.admin {
				continue
			}
			path := strings.TrimPrefix(pattern, "POST ")
			path = strings.NewReplacer("{name}", "example", "{id}", "1", "{key}", "nginx", "{action}", "install").Replace(path)
			if !resourcePath(s.Resource, path) {
				continue
			}
			if !sa.delegated || rl.min == "" {
				available = true
			} else {
				for _, role := range sa.user.Sites {
					if role.AtLeast(rl.min) {
						available = true
						break
					}
				}
			}
		}
		if available {
			out = append(out, actionChoice{g.ID, slices.Contains(sa.acct.ProtectedActions, g.ID)})
		}
	}
	return out
}

func (s *Server) actionSettingsError(w http.ResponseWriter, r *http.Request, ss webauth.Session, status int, key string) {
	s.showSettings(w, r, ss, status, settingsView{Error: translatorForWriter(w)(key), Which: "protection"}, nil)
}

func (s *Server) saveActionProtection(w http.ResponseWriter, r *http.Request, ss webauth.Session) {
	s.accountMu.Lock()
	defer s.accountMu.Unlock()
	sa, err := s.loadSettingsAccount(ss)
	_, sessionOK := s.Sessions.Get(s.sessionToken(r))
	if err != nil || !sessionOK || !s.canSave(sa) || sa.acct.TOTP == "" {
		s.actionSettingsError(w, r, ss, http.StatusForbidden, "set.unavailable")
		return
	}
	allowed := map[string]bool{}
	for _, c := range s.actionChoices(sa) {
		allowed[c.ID] = true
	}
	var selected []string
	switch r.PostFormValue("mode") {
	case "login":
	case "actions":
		wants := r.PostForm["protect"]
		for _, id := range wants {
			if !allowed[id] {
				s.actionSettingsError(w, r, ss, http.StatusBadRequest, "action.invalid")
				return
			}
		}
		for _, g := range actionGroups {
			// Preserve selections temporarily unavailable because of a RAM tier or role change.
			if slices.Contains(wants, g.ID) || (!allowed[g.ID] && slices.Contains(sa.acct.ProtectedActions, g.ID)) {
				selected = append(selected, g.ID)
			}
		}
		if len(selected) == 0 {
			s.actionSettingsError(w, r, ss, http.StatusBadRequest, "action.invalid")
			return
		}
	default:
		s.actionSettingsError(w, r, ss, http.StatusBadRequest, "action.invalid")
		return
	}
	status := s.verifyActionCode(r, &sa, r.PostFormValue("code"), "policy", "")
	if status != 0 {
		s.actionSettingsError(w, r, ss, status, actionError(status))
		return
	}
	sa.acct.ProtectedActions = selected
	if err := s.saveSettingsAccount(sa); err != nil {
		s.actionSettingsError(w, r, ss, http.StatusServiceUnavailable, "set.save")
		return
	}
	s.note(r, "account.action_policy", "", "user="+ss.User+" actions="+strings.Join(selected, ","), false)
	s.settingsDone(w, r, translatorForWriter(w)("action.saved"))
}

// Called with accountMu held. Store the used step before allowing any action,
// sharing replay prevention with both login and account settings.
func (s *Server) verifyActionCode(r *http.Request, sa *settingsAccount, code, group, target string) int {
	key := "action2fa:" + sa.acct.User
	release, delay := s.Throttle.Admit(key)
	if delay > 0 {
		return http.StatusTooManyRequests
	}
	defer release()
	step, good := webauth.VerifyTOTP(sa.acct.TOTP, code, time.Now(), sa.acct.TOTPStep)
	if sa.acct.TOTP == "" || !good {
		s.Throttle.Fail(key)
		s.note(r, "account.action_2fa_fail", target, "user="+sa.acct.User+" action="+group, true)
		log.Printf("login failed from %s", s.clientAddr(r))
		return http.StatusUnauthorized
	}
	if !s.canSave(*sa) {
		return http.StatusServiceUnavailable
	}
	sa.acct.TOTPStep = step
	if err := s.saveSettingsAccount(*sa); err != nil {
		return http.StatusServiceUnavailable
	}
	s.Throttle.Reset(key)
	s.note(r, "account.action_2fa", target, "user="+sa.acct.User+" action="+group, false)
	return 0
}

func actionError(status int) string {
	switch status {
	case http.StatusTooManyRequests:
		return "action.locked"
	case http.StatusServiceUnavailable:
		return "set.save"
	default:
		return "action.wrong"
	}
}

const actionTTL = 2 * time.Minute
const maxActionPending = 16

type pendingAction struct {
	session, user, uri, pattern, group, policy, target, generation string
	form                                                           url.Values
	expires                                                        time.Time
	tries                                                          int
}

type terminalGrant struct {
	policy, generation string
	expires            time.Time
}

type actionProtection struct {
	mu       sync.Mutex
	pending  map[string]*pendingAction
	terminal map[string]terminalGrant
}

func actionPolicy(a webauth.Account) string {
	return flashKey(a.TOTP + "\x00" + strings.Join(a.ProtectedActions, ","))
}

func actionSelected(a webauth.Account, group string) bool {
	return a.TOTP != "" && slices.Contains(a.ProtectedActions, group)
}

func (s *Server) actionTarget(r *http.Request) string {
	if r.Pattern == "POST /databases/remove" || actionGroup(r) == "db_password" {
		name, _ := s.dbOwner(r.PostFormValue("name"))
		return name
	}
	name := r.PathValue("name")
	if name == "" {
		name = r.PostFormValue("site")
	}
	if site.ValidName(name) {
		return name
	}
	return ""
}

func actionGeneration(s *Server, target string) (string, bool) {
	if target == "" {
		return "", true
	}
	live, err := s.liveSiteGenerations()
	return live[target], err == nil && live[target] != ""
}

func (s *Server) newAction(p *pendingAction) string {
	a := &s.actions
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.pending == nil {
		a.pending = map[string]*pendingAction{}
	}
	for k, old := range a.pending {
		if time.Now().After(old.expires) {
			delete(a.pending, k)
		}
	}
	if len(a.pending) >= maxActionPending {
		return ""
	}
	tok := newToken()
	key := flashKey(tok)
	p.expires = time.Now().Add(actionTTL)
	a.pending[key] = p
	time.AfterFunc(actionTTL, func() {
		a.mu.Lock()
		delete(a.pending, key)
		a.mu.Unlock()
	})
	return tok
}

func (s *Server) pendingAction(tok string, r *http.Request, ss webauth.Session) *pendingAction {
	a := &s.actions
	a.mu.Lock()
	defer a.mu.Unlock()
	p := a.pending[flashKey(tok)]
	if p == nil || time.Now().After(p.expires) || p.session != flashKey(s.sessionToken(r)) ||
		p.user != ss.User || p.uri != r.URL.RequestURI() || p.pattern != r.Pattern {
		return nil
	}
	return p
}

func (s *Server) dropAction(tok string, p *pendingAction, failed bool) bool {
	a := &s.actions
	a.mu.Lock()
	defer a.mu.Unlock()
	key := flashKey(tok)
	if a.pending[key] != p || time.Now().After(p.expires) {
		return false
	}
	if failed {
		p.tries++
		if p.tries < maxCodeTries {
			return true
		}
	}
	delete(a.pending, key)
	return !failed
}

type actionChallengeView struct {
	Group, URI, Token, Error, Back string
	Details                        []string
}

func actionDetails(r *http.Request) []string {
	// Only show operation identifiers, never arbitrary passwords, keys or file contents.
	d := []string{r.URL.Path}
	for _, k := range []string{"site", "hosts", "name", "command", "from_kind", "kind", "version", "engine", "backup", "sqlite", "sqlite_as", "mode", "purge", "action"} {
		if v := r.PostFormValue(k); v != "" {
			if len(v) > 256 {
				v = v[:256]
			}
			d = append(d, k+": "+v)
		}
	}
	return d
}

func (s *Server) showAction(w http.ResponseWriter, r *http.Request, ss webauth.Session, status int, group, tok, uri, problem, back string) {
	s.show(w, status, ss, view{Page: "action2fa", Action2FA: &actionChallengeView{
		Group: group, Token: tok, URI: uri, Error: problem, Details: actionDetails(r), Back: back,
	}})
}

func actionBack(group, target string) string {
	if target != "" {
		return "/sites/" + url.PathEscape(target)
	}
	switch group {
	case "password":
		return "/settings"
	case "users":
		return "/users"
	case "site_create":
		return "/sites/new"
	case "services":
		return "/services"
	case "security":
		return "/security"
	case "update", "uninstall":
		return "/update"
	}
	return "/"
}

func restoreActionForm(r *http.Request, p *pendingAction) {
	encoded := p.form.Encode()
	r.Body = io.NopCloser(strings.NewReader(encoded))
	r.ContentLength = int64(len(encoded))
	r.PostForm = cloneActionValues(p.form)
	r.Form = cloneActionValues(p.form)
	for k, v := range r.URL.Query() {
		r.Form[k] = append(r.Form[k], v...)
	}
}

func cloneActionValues(v url.Values) url.Values {
	out := make(url.Values, len(v))
	for k, x := range v {
		out[k] = slices.Clone(x)
	}
	return out
}

// authorizeAction is the only path to an authenticated handler. A confirmation
// restores the server-owned original form before the normal permission check;
// extra form fields on the confirmation can never change that operation.
func (s *Server) authorizeAction(w http.ResponseWriter, r *http.Request, ss webauth.Session) bool {
	group := actionGroup(r)
	token := r.PostForm.Get("_action_pending")
	code := r.PostForm.Get("_action_code")
	var p *pendingAction
	if token != "" {
		media, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type"))
		if media != "application/x-www-form-urlencoded" {
			http.Error(w, "invalid confirmation form", http.StatusBadRequest)
			return false
		}
		p = s.pendingAction(token, r, ss)
		if p == nil || group == "" || p.group != group {
			http.Error(w, translatorForWriter(w)("action.expired"), http.StatusForbidden)
			return false
		}
		restoreActionForm(r, p)
	}
	if !s.allowed(r, ss) {
		s.deny(w, r, ss)
		return false
	}
	// The terminal has its own one-use grant, checked again at the WebSocket.
	if group == "" || group == "terminal" {
		return p == nil
	}
	s.accountMu.Lock()
	sa, err := s.loadSettingsAccount(ss)
	s.accountMu.Unlock()
	if err != nil {
		http.Error(w, "account unavailable", http.StatusServiceUnavailable)
		return false
	}
	if p == nil && !actionSelected(sa.acct, group) {
		return true
	}
	media, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if r.Method != http.MethodPost || media != "application/x-www-form-urlencoded" || r.MultipartForm != nil || len(r.PostForm.Encode()) > maxBody {
		http.Error(w, "unsupported protected form", http.StatusBadRequest)
		return false
	}
	target := s.actionTarget(r)
	back := actionBack(group, target)
	if p == nil {
		generation, ok := actionGeneration(s, target)
		if !ok {
			http.Error(w, "site unavailable", http.StatusConflict)
			return false
		}
		p = &pendingAction{session: flashKey(s.sessionToken(r)), user: ss.User, uri: r.URL.RequestURI(), pattern: r.Pattern,
			group: group, policy: actionPolicy(sa.acct), target: target, generation: generation, form: cloneActionValues(r.PostForm)}
		delete(p.form, "_action_pending")
		delete(p.form, "_action_code")
		token = s.newAction(p)
		if token == "" {
			http.Error(w, translatorForWriter(w)("action.locked"), http.StatusTooManyRequests)
			return false
		}
		s.showAction(w, r, ss, http.StatusOK, group, token, p.uri, "", back)
		return false
	}
	s.accountMu.Lock()
	defer s.accountMu.Unlock()
	sa, err = s.loadSettingsAccount(ss)
	_, sessionOK := s.Sessions.Get(s.sessionToken(r))
	generation, genOK := actionGeneration(s, target)
	if err != nil || !sessionOK || !actionSelected(sa.acct, group) || p.policy != actionPolicy(sa.acct) ||
		p.target != target || !genOK || p.generation != generation || s.pendingAction(token, r, ss) != p || !s.allowed(r, ss) {
		s.dropAction(token, p, false)
		http.Error(w, translatorForWriter(w)("action.expired"), http.StatusForbidden)
		return false
	}
	status := s.verifyActionCode(r, &sa, code, group, target)
	if status != 0 {
		if status == http.StatusUnauthorized && !s.dropAction(token, p, true) {
			http.Error(w, translatorForWriter(w)("action.expired"), http.StatusForbidden)
		} else {
			s.showAction(w, r, ss, status, group, token, p.uri, translatorForWriter(w)(actionError(status)), back)
		}
		return false
	}
	if !s.dropAction(token, p, false) {
		http.Error(w, translatorForWriter(w)("action.expired"), http.StatusForbidden)
		return false
	}
	return true
}

func terminalGrantKey(session, site string) string { return flashKey(session + "\x00" + site) }

func (s *Server) hasTerminalGrant(r *http.Request, row siteRow, acct webauth.Account, consume bool) bool {
	a := &s.actions
	a.mu.Lock()
	defer a.mu.Unlock()
	key := terminalGrantKey(s.sessionToken(r), row.Name)
	g, ok := a.terminal[key]
	if !ok || row.Generation == "" || g.generation != row.Generation || g.policy != actionPolicy(acct) || time.Now().After(g.expires) {
		delete(a.terminal, key)
		return false
	}
	if consume {
		delete(a.terminal, key)
	}
	return true
}

func (s *Server) terminalPageAllowed(w http.ResponseWriter, r *http.Request, ss webauth.Session, row siteRow) bool {
	sa, err := s.loadSettingsAccount(ss)
	if err != nil {
		http.Error(w, "account unavailable", http.StatusServiceUnavailable)
		return false
	}
	if !actionSelected(sa.acct, "terminal") || s.hasTerminalGrant(r, row, sa.acct, false) {
		return true
	}
	back := "/sites/" + url.PathEscape(row.Name)
	s.showAction(w, r, ss, http.StatusOK, "terminal", "", back+"/terminal/authorize", "", back)
	return false
}

func (s *Server) terminalAuthorize(w http.ResponseWriter, r *http.Request, ss webauth.Session) {
	s.accountMu.Lock()
	defer s.accountMu.Unlock()
	sa, err := s.loadSettingsAccount(ss)
	T := translatorForWriter(w)
	row, status, problem := s.findSiteText(T, r.PathValue("name"))
	if status != 0 {
		http.Error(w, problem, status)
		return
	}
	back := "/sites/" + url.PathEscape(row.Name)
	_, sessionOK := s.Sessions.Get(s.sessionToken(r))
	if err != nil || !sessionOK || !actionSelected(sa.acct, "terminal") || row.Generation == "" || !s.allowed(r, ss) {
		http.Error(w, T("action.expired"), http.StatusForbidden)
		return
	}
	status = s.verifyActionCode(r, &sa, r.PostFormValue("_action_code"), "terminal", row.Name)
	if status != 0 {
		s.showAction(w, r, ss, status, "terminal", "", back+"/terminal/authorize", T(actionError(status)), back)
		return
	}
	a := &s.actions
	a.mu.Lock()
	if a.terminal == nil {
		a.terminal = map[string]terminalGrant{}
	}
	for k, g := range a.terminal {
		if time.Now().After(g.expires) {
			delete(a.terminal, k)
		}
	}
	if len(a.terminal) >= maxActionPending {
		a.mu.Unlock()
		http.Error(w, T("action.locked"), http.StatusTooManyRequests)
		return
	}
	key := terminalGrantKey(s.sessionToken(r), row.Name)
	g := terminalGrant{policy: actionPolicy(sa.acct), generation: row.Generation, expires: time.Now().Add(actionTTL)}
	a.terminal[key] = g
	a.mu.Unlock()
	time.AfterFunc(actionTTL, func() {
		a.mu.Lock()
		if a.terminal[key] == g {
			delete(a.terminal, key)
		}
		a.mu.Unlock()
	})
	http.Redirect(w, r, back+"/terminal", http.StatusSeeOther)
}

func (s *Server) terminalSocketAllowed(w http.ResponseWriter, r *http.Request, ss webauth.Session, row siteRow) bool {
	sa, err := s.loadSettingsAccount(ss)
	if err != nil {
		http.Error(w, "account unavailable", http.StatusServiceUnavailable)
		return false
	}
	if !actionSelected(sa.acct, "terminal") || s.hasTerminalGrant(r, row, sa.acct, true) {
		return true
	}
	http.Error(w, translatorForWriter(w)("action.expired"), http.StatusForbidden)
	return false
}

