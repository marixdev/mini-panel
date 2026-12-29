package web

import (
	"net/http"
	"net/url"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"mpn/internal/ctl"
	"mpn/internal/webauth"
)

var actionPendingRE = regexp.MustCompile(`name="_action_pending" value="([^"]+)"`)

func actionTestPanel(t *testing.T) (*Server, http.Handler, *fakeHelper, *acctStore, *http.Cookie, string, string) {
	t.Helper()
	secret, err := webauth.NewTOTPSecret()
	if err != nil {
		t.Fatal(err)
	}
	st := &acctStore{a: account()}
	s := newServer()
	s.Account, s.SaveAccount = st.get, st.set
	f := &fakeHelper{answer: func(r ctl.Request) (ctl.Response, error) {
		if r.Op == "site.list" {
			return ctl.Response{OK: true, Output: `[{"name":"blog","kind":"static","user":"blog","generation":"generation-one"},{"name":"other","kind":"static","user":"other","generation":"generation-two"}]`}, nil
		}
		return ctl.Response{OK: true}, nil
	}}
	s.Call = f.call
	h := s.Handler()
	token, ss := s.Sessions.Create("admin", false)
	c := &http.Cookie{Name: s.cookieName(), Value: token}
	a, _ := st.get()
	a.TOTP = secret
	if err := st.set(a); err != nil {
		t.Fatal(err)
	}
	return s, h, f, st, c, ss.CSRF, secret
}

func TestActionProtectionPolicy(t *testing.T) {
	_, h, _, st, c, csrf, secret := actionTestPanel(t)
	page := do(h, "GET", "/settings", nil, cookie(c))
	if page.Code != 200 || !strings.Contains(page.Body.String(), `name="mode" value="login" checked`) || !strings.Contains(page.Body.String(), `value="site_kind"`) {
		t.Fatalf("default login-only controls missing: %d", page.Code)
	}
	form := url.Values{"csrf": {csrf}, "mode": {"actions"}, "protect": {"site_kind", "site_delete"}, "code": {"not-a-code"}}
	if w := do(h, "POST", "/settings/2fa/protection", form, cookie(c)); w.Code != 401 {
		t.Fatalf("wrong code: %d", w.Code)
	}
	a, _ := st.get()
	if len(a.ProtectedActions) != 0 {
		t.Fatal("wrong code changed policy")
	}
	code, _ := webauth.CodeAt(secret, time.Now())
	form.Set("code", code)
	if w := do(h, "POST", "/settings/2fa/protection", form, cookie(c)); w.Code != 303 {
		t.Fatalf("save: %d %s", w.Code, w.Body.String())
	}
	a, _ = st.get()
	if !slices.Equal(a.ProtectedActions, []string{"site_delete", "site_kind"}) || a.TOTPStep == 0 {
		t.Fatalf("not persisted: %+v", a)
	}
	form.Set("mode", "login")
	if w := do(h, "POST", "/settings/2fa/protection", form, cookie(c)); w.Code != 401 {
		t.Fatalf("replayed code: %d", w.Code)
	}
	a, _ = st.get()
	if len(a.ProtectedActions) != 2 {
		t.Fatal("replay disabled policy")
	}
	next, _ := webauth.CodeAt(secret, time.Unix((a.TOTPStep+1)*30, 0))
	form.Set("code", next)
	if w := do(h, "POST", "/settings/2fa/protection", form, cookie(c)); w.Code != 303 {
		t.Fatalf("fresh code: %d", w.Code)
	}
	a, _ = st.get()
	if len(a.ProtectedActions) != 0 {
		t.Fatal("login-only was not saved")
	}
}

func TestActionProtectionBindsFormSessionAndRouteAndConsumesOTP(t *testing.T) {
	s, h, f, st, c, csrf, secret := actionTestPanel(t)
	a, _ := st.get()
	a.ProtectedActions = []string{"site_delete"}
	_ = st.set(a)
	start := func() string {
		w := do(h, "POST", "/sites/remove", url.Values{"csrf": {csrf}, "site": {"blog"}, "confirm": {"blog"}}, cookie(c))
		m := actionPendingRE.FindStringSubmatch(w.Body.String())
		if w.Code != 200 || len(m) != 2 {
			t.Fatalf("challenge: %d %s", w.Code, w.Body.String())
		}
		return m[1]
	}
	token := start()
	otherToken, otherSession := s.Sessions.Create("admin", false)
	other := &http.Cookie{Name: s.cookieName(), Value: otherToken}
	code, _ := webauth.CodeAt(secret, time.Now())
	confirm := func(tok, otp, csrf string) url.Values {
		return url.Values{"csrf": {csrf}, "_action_pending": {tok}, "_action_code": {otp}, "site": {"other"}, "confirm": {"other"}, "purge": {"on"}}
	}
	if w := do(h, "POST", "/sites/remove", confirm(token, code, otherSession.CSRF), cookie(other)); w.Code != 403 {
		t.Fatalf("other session: %d", w.Code)
	}
	if w := do(h, "POST", "/sites/apply", confirm(token, code, csrf), cookie(c)); w.Code != 403 {
		t.Fatalf("other route: %d", w.Code)
	}
	if w := do(h, "POST", "/sites/remove", confirm(token, "not-a-code", csrf), cookie(c)); w.Code != 401 {
		t.Fatalf("wrong code: %d", w.Code)
	}
	if slices.Contains(f.ops(), "site.remove") {
		t.Fatal("root mutation before verification")
	}
	if w := do(h, "POST", "/sites/remove", confirm(token, code, csrf), cookie(c)); w.Code != 303 {
		t.Fatalf("correct code: %d %s", w.Code, w.Body.String())
	}
	var count int
	for _, req := range f.reqs {
		if req.Op == "site.remove" {
			count++
			if req.Site != "blog" || req.Purge {
				t.Fatalf("confirmation tampered original action: %+v", req)
			}
		}
	}
	if count != 1 {
		t.Fatalf("expected one mutation, got %d", count)
	}
	if w := do(h, "POST", "/sites/remove", confirm(token, code, csrf), cookie(c)); w.Code != 403 {
		t.Fatalf("replayed request: %d", w.Code)
	}
	token = start()
	if w := do(h, "POST", "/sites/remove", confirm(token, code, csrf), cookie(c)); w.Code != 401 {
		t.Fatalf("replayed OTP: %d", w.Code)
	}
	if w := do(h, "POST", "/sites/apply", url.Values{"csrf": {csrf}, "site": {"blog"}}, cookie(c)); w.Code != 303 {
		t.Fatalf("unselected route: %d", w.Code)
	}
}

func TestActionProtectionRejectsSiteRecreation(t *testing.T) {
	_, h, f, st, c, csrf, secret := actionTestPanel(t)
	a, _ := st.get()
	a.ProtectedActions = []string{"site_delete"}
	_ = st.set(a)
	w := do(h, "POST", "/sites/remove", url.Values{"csrf": {csrf}, "site": {"blog"}, "confirm": {"blog"}}, cookie(c))
	m := actionPendingRE.FindStringSubmatch(w.Body.String())
	if len(m) != 2 {
		t.Fatalf("missing challenge: %d", w.Code)
	}
	f.answer = func(r ctl.Request) (ctl.Response, error) {
		return ctl.Response{OK: true, Output: `[{"name":"blog","generation":"new-generation"}]`}, nil
	}
	code, _ := webauth.CodeAt(secret, time.Now())
	if got := post(h, "/sites/remove", csrf, c, "_action_pending", m[1], "_action_code", code); got.StatusCode != 403 {
		t.Fatalf("recreated website: %d", got.StatusCode)
	}
	if slices.Contains(f.ops(), "site.remove") {
		t.Fatal("recreated website was changed")
	}
}

func TestActionProtectionTerminalGrantIsSingleUse(t *testing.T) {
	s, h, _, st, c, csrf, secret := actionTestPanel(t)
	a, _ := st.get()
	a.ProtectedActions = []string{"terminal"}
	_ = st.set(a)
	ws := "/sites/blog/terminal/ws?csrf=" + url.QueryEscape(csrf)
	if w := do(h, "GET", ws, nil, cookie(c)); w.Code != 403 {
		t.Fatalf("direct websocket: %d", w.Code)
	}
	if w := do(h, "GET", "/sites/blog/terminal", nil, cookie(c)); w.Code != 200 || !strings.Contains(w.Body.String(), "/terminal/authorize") {
		t.Fatalf("terminal confirmation: %d", w.Code)
	}
	code, _ := webauth.CodeAt(secret, time.Now())
	if r := post(h, "/sites/blog/terminal/authorize", csrf, c, "_action_code", code); r.StatusCode != 303 {
		t.Fatalf("authorize: %d", r.StatusCode)
	}
	if w := do(h, "GET", "/sites/other/terminal/ws?csrf="+url.QueryEscape(csrf), nil, cookie(c)); w.Code != 403 {
		t.Fatalf("different website: %d", w.Code)
	}
	// With no dialer, admission reaches the normal service-unavailable check.
	if w := do(h, "GET", ws, nil, cookie(c)); w.Code != 503 {
		t.Fatalf("grant: %d", w.Code)
	}
	if w := do(h, "GET", ws, nil, cookie(c)); w.Code != 403 {
		t.Fatalf("reused grant: %d", w.Code)
	}
	if len(s.actions.terminal) != 0 {
		t.Fatal("grant was not consumed")
	}
}

func TestDelegatedActionProtectionDoesNotGrantPrivileges(t *testing.T) {
	s, h, _, _, _, _, secret := actionTestPanel(t)
	s.UsersFile = filepath.Join(t.TempDir(), "users.json")
	u := webauth.User{Name: "delegate", Hash: account().Hash, TOTP: secret, Sites: map[string]webauth.Role{"blog": webauth.RoleFull}, SiteGenerations: map[string]string{"blog": "generation-one"}, ProtectedActions: []string{"terminal"}}
	if err := webauth.SaveUsers(s.UsersFile, []webauth.User{u}, "admin", -1, -1); err != nil {
		t.Fatal(err)
	}
	token, ss := s.Sessions.Create(u.Name, false)
	c := &http.Cookie{Name: s.cookieName(), Value: token}
	page := do(h, "GET", "/settings", nil, cookie(c))
	if page.Code != 200 || !strings.Contains(page.Body.String(), `value="terminal" checked`) || strings.Contains(page.Body.String(), `value="site_kind"`) {
		t.Fatalf("delegated choices: %d", page.Code)
	}
	if r := post(h, "/sites/blog/kind", ss.CSRF, c, "kind", "php"); r.StatusCode != 403 {
		t.Fatalf("administrator-only action: %d", r.StatusCode)
	}
	if w := do(h, "GET", "/sites/other/terminal", nil, cookie(c)); w.Code != 403 {
		t.Fatalf("unowned website: %d", w.Code)
	}
	if r := post(h, "/settings/2fa/protection", ss.CSRF, c, "mode", "actions", "protect", "site_kind", "code", "123456"); r.StatusCode != 400 {
		t.Fatalf("administrator-only selection: %d", r.StatusCode)
	}
}

func TestActionProtectionGroupsReferToRegisteredRoutes(t *testing.T) {
	seen := map[string]bool{}
	for _, g := range actionGroups {
		for _, pattern := range g.Routes {
			if seen[pattern] {
				t.Errorf("duplicate action group: %s", pattern)
			}
			seen[pattern] = true
			if _, ok := accessRules[pattern]; !ok {
				t.Errorf("unregistered protected route: %s", pattern)
			}
		}
		for lang, catalog := range catalogs {
			if catalog["action.group."+g.ID] == "" {
				t.Errorf("missing %s translation %s", lang, g.ID)
			}
		}
	}
}

func TestActionProtectionChangingWebsiteTypeRequiresFreshCode(t *testing.T) {
	_, h, f, st, c, csrf, secret := actionTestPanel(t)
	a, _ := st.get()
	a.ProtectedActions = []string{"site_kind"}
	_ = st.set(a)
	// The gate runs before even the website-kind handler's validation/helper work.
	w := do(h, "POST", "/sites/blog/kind", url.Values{"csrf": {csrf}, "from_kind": {"static"}, "kind": {"php"}}, cookie(c))
	m := actionPendingRE.FindStringSubmatch(w.Body.String())
	if w.Code != 200 || len(m) != 2 || !strings.Contains(w.Body.String(), "kind: php") {
		t.Fatalf("kind challenge: %d", w.Code)
	}
	if slices.Contains(f.ops(), "site.kind") {
		t.Fatal("website type changed before verification")
	}
	// The same OTP that was already accepted at sign-in cannot authorize a change.
	code, _ := webauth.CodeAt(secret, time.Now())
	step, ok := webauth.VerifyTOTP(secret, code, time.Now(), 0)
	if !ok {
		t.Fatal("could not make code")
	}
	a.TOTPStep = step
	_ = st.set(a)
	if r := post(h, "/sites/blog/kind", csrf, c, "_action_pending", m[1], "_action_code", code); r.StatusCode != 401 {
		t.Fatalf("login-code replay: %d", r.StatusCode)
	}
	if slices.Contains(f.ops(), "site.kind") {
		t.Fatal("replayed login code changed website kind")
	}
}

func TestActionProtectionSaveFailureNeverExecutes(t *testing.T) {
	s, h, f, st, c, csrf, secret := actionTestPanel(t)
	a, _ := st.get()
	a.ProtectedActions = []string{"site_delete"}
	_ = st.set(a)
	w := do(h, "POST", "/sites/remove", url.Values{"csrf": {csrf}, "site": {"blog"}, "confirm": {"blog"}}, cookie(c))
	m := actionPendingRE.FindStringSubmatch(w.Body.String())
	if len(m) != 2 {
		t.Fatalf("missing challenge: %d", w.Code)
	}
	s.SaveAccount = func(webauth.Account) error { return errSaveFailed }
	code, _ := webauth.CodeAt(secret, time.Now())
	if r := post(h, "/sites/remove", csrf, c, "_action_pending", m[1], "_action_code", code); r.StatusCode != 503 {
		t.Fatalf("disk failure: %d", r.StatusCode)
	}
	if slices.Contains(f.ops(), "site.remove") {
		t.Fatal("action executed without durable replay protection")
	}
}
