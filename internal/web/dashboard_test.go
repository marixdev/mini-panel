package web

import (
	"net/http"
	"strings"
	"testing"

	"mpn/internal/webauth"
)

func TestDashboardShowsActualSitesChartsAndActivity(t *testing.T) {
	h, _, c, _ := setupWith(t, byOp(map[string]string{
		"site.list":  `[{"name":"blog","kind":"php","hostnames":["blog.example.com"]}]`,
		"audit.list": `{"entries":[{"at":1790000000,"op":"site.add","site":"blog"}],"total":1}`,
	}), monitored)
	resp := do(h, "GET", "/dashboard?range=6h", nil, cookie(c))
	if resp.Code != http.StatusOK {
		t.Fatalf("dashboard status = %d", resp.Code)
	}
	body := resp.Body.String()
	for _, want := range []string{
		`href="/dashboard" class="nav-link" aria-current="page"`,
		`href="/dashboard?range=6h" aria-current="true"`,
		`href="/sites/blog"`, `data-panel-site="blog.example.com "`,
		`href="/notify"`, `href="https://ko-fi.com/marixdev"`,
		`href="https://github.com/marixdev/mini-panel"`, " · blog", "</html>",
	} {
		if !strings.Contains(body, want) {
			t.Errorf("dashboard missing %q", want)
		}
	}
	if count := strings.Count(body, `data-chart="`); count != 2 {
		t.Errorf("dashboard has %d charts, want 2", count)
	}
}

func TestDashboardOpensAfterAdminSignIn(t *testing.T) {
	h, _, _, _ := setup(t, byOp(nil))
	w := login(h, goodPW)
	if w.Code != http.StatusSeeOther || w.Header().Get("Location") != "/dashboard" {
		t.Errorf("admin sign-in = %d to %q", w.Code, w.Header().Get("Location"))
	}
}

func TestWebsiteSearchMatchesHostnames(t *testing.T) {
	h, _, c, _ := setup(t, byOp(map[string]string{
		"site.list": `[{"name":"blog","kind":"php","hostnames":["portal.example.com"]},{"name":"shop","kind":"static","hostnames":["shop.example.com"]}]`,
	}))
	body := do(h, "GET", "/?q=PORTAL.EXAMPLE", nil, cookie(c)).Body.String()
	if !strings.Contains(body, `href="/sites/blog"`) || strings.Contains(body, `href="/sites/shop"`) {
		t.Error("website search did not filter by hostname")
	}
}

func TestDashboardIsAdminOnly(t *testing.T) {
	u := userWith(t, "ann", map[string]webauth.Role{"blog": webauth.RoleView})
	h, _, f := delegatedPanel(t, []webauth.User{u}, []string{"blog"})
	c := signIn(t, h, "ann", delegatedPW)
	body := do(h, "GET", "/", nil, cookie(c)).Body.String()
	if strings.Contains(body, `href="/dashboard"`) || strings.Contains(body, `href="/notify"`) {
		t.Error("delegated navigation contains a server-wide item")
	}
	before := len(f.ops())
	if resp := do(h, "GET", "/dashboard", nil, cookie(c)); resp.Code != http.StatusForbidden {
		t.Errorf("delegated dashboard status = %d, want 403", resp.Code)
	}
	if len(f.ops()) != before {
		t.Error("delegated dashboard request reached the helper")
	}
}
