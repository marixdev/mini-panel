package web

import (
	"net/url"
	"strings"
	"testing"

	"mpn/internal/ctl"
)

func TestSQLiteManagementVisibilityAndActions(t *testing.T) {
	installed := false
	h, f, c, csrf := setup(t, func(r ctl.Request) (ctl.Response, error) {
		switch r.Op {
		case "site.list":
			return ctl.Response{OK: true, Output: blogList}, nil
		case "services.status":
			if installed {
				return ctl.Response{OK: true, Output: `[{"key":"sqlite","installed":true}]`}, nil
			}
			return ctl.Response{OK: true, Output: `[{"key":"sqlite","installed":false}]`}, nil
		case "db.list":
			return ctl.Response{OK: true, Output: "[]"}, nil
		case "db.sqlite.list":
			return ctl.Response{OK: true, Output: `[{"ID":"demo","Path":"/home/blog/.mpn-sqlite/demo.sqlite3"}]`}, nil
		case "db.sqlite.cell":
			return ctl.Response{OK: true, Output: `{"Row":"1","Column":"title","Kind":"text","Value":"<script>","Token":"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa","Editable":true}`}, nil
		default:
			return ctl.Response{OK: true}, nil
		}
	})
	page := func() string { return do(h, "GET", "/sites/blog/databases", nil, cookie(c)).Body.String() }
	if strings.Contains(page(), `value="sqlite"`) {
		t.Fatal("SQLite creation shown before installation")
	}
	do(h, "POST", "/databases/add", url.Values{"csrf": {csrf}, "site": {"blog"}, "name": {"demo"}, "engine": {"sqlite"}}, cookie(c))
	for _, r := range f.reqs {
		if r.Op == "db.sqlite.create" {
			t.Fatal("creation allowed without SQLite")
		}
	}
	installed = true
	body := page()
	for _, want := range []string{`data-copy="/home/blog/.mpn-sqlite/demo.sqlite3"`, `/databases/sqlite/remove?site=blog`, `value="sqlite"`} {
		if !strings.Contains(body, want) {
			t.Errorf("missing %s", want)
		}
	}
	w := do(h, "GET", "/databases/sqlite/edit?site=blog&name=demo&table=items&row=1&column=title", nil, cookie(c))
	if w.Code != 200 || !strings.Contains(w.Body.String(), "&lt;script&gt;") || w.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("edit page failed: %d", w.Code)
	}
	form := url.Values{"csrf": {csrf}, "site": {"blog"}, "name": {"demo"}, "confirm": {"bad"}}
	do(h, "POST", "/databases/sqlite/remove", form, cookie(c))
	for _, r := range f.reqs {
		if r.Op == "db.sqlite.remove" {
			t.Fatal("bad confirmation allowed")
		}
	}
	form.Set("confirm", "demo")
	do(h, "POST", "/databases/sqlite/remove", form, cookie(c))
	found := false
	for _, r := range f.reqs {
		if r.Op == "db.sqlite.remove" && r.Site == "blog" && r.Name == "demo" {
			found = true
		}
	}
	if !found {
		t.Fatal("valid deletion did not reach helper")
	}
}
