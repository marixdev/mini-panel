package web

import (
	"strings"
	"testing"

	"mpn/internal/ctl"
	"mpn/internal/webauth"
)

func TestSQLiteBrowserEnforcesDelegatedSiteAndFlag(t *testing.T) {
	manage := userWith(t, "manage", map[string]webauth.Role{"shop": webauth.RoleManage})
	manage.PMA = true
	off := userWith(t, "off", map[string]webauth.Role{"shop": webauth.RoleFull})
	viewer := userWith(t, "viewer", map[string]webauth.Role{"shop": webauth.RoleView})
	viewer.PMA = true
	other := userWith(t, "other", map[string]webauth.Role{"blog": webauth.RoleFull})
	other.PMA = true
	h, s, f := delegatedPanel(t, []webauth.User{manage, off, viewer, other}, []string{"shop", "blog"})
	calls := 0
	s.Call = func(req ctl.Request) (ctl.Response, error) {
		if req.Op == "services.status" {
			return okAnswer(`[{"key":"sqlite","installed":true}]`)(req)
		}
		if req.Op == "db.sqlite.browse" {
			calls++
			if req.Site != "shop" || req.Name != "data" || req.SQLiteTable != "items" {
				t.Fatalf("unexpected request: %#v", req)
			}
			return okAnswer(`{"Tables":["items"],"Table":"items","Columns":["value"],"Rows":[["<script>"]],"RowIDs":["1"]} `)(req)
		}
		return f.call(req)
	}
	target := "/databases/sqlite?site=shop&name=data&table=items"
	for _, name := range []string{"off", "viewer", "other"} {
		c := signIn(t, h, name, delegatedPW)
		if w := do(h, "GET", target, nil, cookie(c)); w.Code != 403 {
			t.Errorf("%s: %d, want 403", name, w.Code)
		}
	}
	if calls != 0 {
		t.Fatal("denied request reached data worker")
	}
	c := signIn(t, h, "manage", delegatedPW)
	w := do(h, "GET", target, nil, cookie(c))
	if w.Code != 200 || !strings.Contains(w.Body.String(), "&lt;script&gt;") || w.Header().Get("Cache-Control") != "no-store" || calls != 1 {
		t.Fatalf("authorized preview: status %d; calls %d", w.Code, calls)
	}
	f.answer = okAnswer(`[{"name":"shop","generation":"new-shop"}]`)
	if w := do(h, "GET", target, nil, cookie(c)); w.Code != 403 || calls != 1 {
		t.Fatal("stale role allowed to browse")
	}
}
