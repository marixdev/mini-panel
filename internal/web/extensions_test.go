package web

import (
	"net/http"
	"net/url"
	"strings"
	"testing"

	"mpn/internal/resourceprofile"
)

func TestExtensionOverviewAndMutation(t *testing.T) {
	info := strings.TrimSuffix(phpInfo(), "}") + `,"php_extensions":[{"id":"sqlite3","loaded":true,"can_set":true},{"id":"core","loaded":true,"can_set":false}],"php_overrides":{"sqlite3":false}}`
	h, f, c, tok := setupWith(t, byOp(map[string]string{"site.list": blogList, "site.info": info, "site.extensions": "saved"}), func(s *Server) { s.Resource = resourceprofile.Full })
	body := do(h, "GET", "/sites/blog", nil, cookie(c)).Body.String()
	if !strings.Contains(body, `action="/sites/blog/extensions"`) || !strings.Contains(body, `name="ext_sqlite3"`) || strings.Contains(body, `name="ext_core"`) {
		t.Fatal("missing isolated PHP controls or required module editable")
	}
	form := url.Values{"csrf": {tok}, "php": {"8.4"}, "ext_sqlite3": {"off"}, "ext_ioncube": {"on"}, "name": {"other"}}
	w := do(h, "POST", "/sites/blog/extensions", form, cookie(c))
	if w.Code >= 400 {
		t.Fatalf("save status %d: %s", w.Code, w.Body.String())
	}
	var found bool
	for _, r := range f.reqs {
		if r.Op == "site.extensions" {
			found = true
			if r.Site != "blog" || r.PHP != "8.4" || len(r.PHPExtensions) != 2 || r.PHPExtensions["sqlite3"] || !r.PHPExtensions["ioncube"] {
				t.Fatalf("incorrect request: %+v", r)
			}
		}
	}
	if !found {
		t.Fatal("no mutation")
	}
	form.Set("ext_../../etc/passwd", "on")
	if w := do(h, "POST", "/sites/blog/extensions", form, cookie(c)); w.Code != http.StatusBadRequest {
		t.Fatalf("invalid selection status %d", w.Code)
	}
	h, _, c, tok = setupWith(t, byOp(map[string]string{"site.list": blogList, "site.info": info}), func(s *Server) { s.Resource = resourceprofile.Compact })
	if body := do(h, "GET", "/sites/blog", nil, cookie(c)).Body.String(); strings.Contains(body, `action="/sites/blog/extensions"`) {
		t.Fatal("compact host exposes independent extension controls")
	}
	form = url.Values{"csrf": {tok}, "php": {"8.4"}, "ext_sqlite3": {"off"}}
	if w := do(h, "POST", "/sites/blog/extensions", form, cookie(c)); w.Code < 400 {
		t.Fatal("compact host allows extension profile")
	}
}
