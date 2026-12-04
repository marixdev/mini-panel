package web

import (
	"net/url"
	"regexp"
	"strings"
	"testing"

	"mpn/internal/ctl"
)

var adminerKey = []byte(strings.Repeat("a", 40))

func withAdminer(s *Server) { s.AdminerPort, s.AdminerKey = 2613, adminerKey }

func adminerAnswers() func(ctl.Request) (ctl.Response, error) {
	return byOp(map[string]string{
		"db.list":        `[{"name":"blog","site":"blog","engine":"postgresql"}]`,
		"site.list":      blogList,
		"db.adminer":     `{"user":"` + pmaTestUser + `","password":"` + pmaTestPass + `","database":"blog","expires":1893456000}`,
		"db.adminerdrop": "dropped",
	})
}

var adminerTicketRe = regexp.MustCompile(`:2613/\?mpn_ticket=([A-Za-z0-9_-]+)`)

func TestAdminerOpensOnItsOwnPortWithATicketThatWorksOnce(t *testing.T) {
	h, f, c, tok := setupWith(t, adminerAnswers(), withAdminer)
	w := do(h, "POST", "/databases/adminer", url.Values{"csrf": {tok}, "name": {"blog"}}, cookie(c))
	m := adminerTicketRe.FindStringSubmatch(w.Body.String())
	if w.Code != 200 || m == nil {
		t.Fatalf("%d %s", w.Code, w.Body.String())
	}
	if strings.Contains(w.Body.String(), pmaTestPass) {
		t.Fatal("the password must never reach the browser")
	}
	if f.reqs[len(f.reqs)-1].Op != "db.adminer" {
		t.Errorf("%+v", f.reqs)
	}
	if w := do(h, "GET", "/_adminer/ticket?t="+m[1], nil, header("X-Mpn-Key", string(pmaKey))); w.Code != 404 {
		t.Errorf("the key of phpMyAdmin must not trade Adminer's tickets: %d", w.Code)
	}
	key := header("X-Mpn-Key", string(adminerKey))
	w = do(h, "GET", "/_adminer/ticket?t="+m[1], nil, key)
	if w.Code != 200 || !strings.Contains(w.Body.String(), `"password":"`+pmaTestPass+`"`) || !strings.Contains(w.Body.String(), `"expires":1893456000`) {
		t.Fatalf("%d %s", w.Code, w.Body.String())
	}
	if w := do(h, "GET", "/_adminer/ticket?t="+m[1], nil, key); w.Code != 404 {
		t.Errorf("a ticket works once: %d", w.Code)
	}
	if w := do(h, "GET", "/_adminer/end?u=root", nil, key); w.Code != 404 {
		t.Errorf("only a temporary role may be ended: %d", w.Code)
	}
	if w := do(h, "GET", "/_adminer/end?u="+pmaTestUser, nil, key); w.Code != 204 || f.reqs[len(f.reqs)-1].Op != "db.adminerdrop" {
		t.Errorf("%d %+v", w.Code, f.reqs[len(f.reqs)-1])
	}
}

func TestAdminerIsClosedWhenItIsNotInstalled(t *testing.T) {
	h, _, c, tok := setupWith(t, adminerAnswers(), nil)
	if w := do(h, "POST", "/databases/adminer", url.Values{"csrf": {tok}, "name": {"blog"}}, cookie(c)); w.Code != 404 {
		t.Errorf("%d", w.Code)
	}
	if w := do(h, "GET", "/_adminer/ticket?t=x", nil, header("X-Mpn-Key", string(adminerKey))); w.Code != 404 {
		t.Errorf("%d", w.Code)
	}
}

func TestPostgresDatabasesShowTheAdminerButton(t *testing.T) {
	h, _, c, _ := setupWith(t, adminerAnswers(), func(s *Server) { withAdminer(s); withPMA(s) })
	w := do(h, "GET", "/sites/blog/databases", nil, cookie(c))
	body := w.Body.String()
	if !strings.Contains(body, `action="/databases/adminer"`) || strings.Contains(body, `action="/databases/pma"`) {
		t.Errorf("a PostgreSQL database opens in Adminer only:\n%s", body)
	}
}
