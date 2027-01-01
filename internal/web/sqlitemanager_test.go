package web

import (
	"encoding/json"
	"net/url"
	"strings"
	"testing"

	"mpn/internal/ctl"
	"mpn/internal/webauth"
)

func TestSQLiteManagerScopedVersionKey(t *testing.T) {
	key := sealManagerKey("session", "shop", "db", "generation", "items", "1:digest")
	if raw, ok := openManagerKey("session", "shop", "db", "generation", "items", key); !ok || raw != "1:digest" {
		t.Fatal("valid key rejected")
	}
	for _, scope := range [][5]string{{"other", "shop", "db", "generation", "items"}, {"session", "other", "db", "generation", "items"}, {"session", "shop", "other", "generation", "items"}, {"session", "shop", "db", "changed", "items"}, {"session", "shop", "db", "generation", "other"}} {
		if _, ok := openManagerKey(scope[0], scope[1], scope[2], scope[3], scope[4], key); ok {
			t.Fatal("cross scope token accepted")
		}
	}
	if _, ok := openManagerKey("session", "shop", "db", "generation", "items", key+"x"); ok {
		t.Fatal("tampered key accepted")
	}
	for _, lang := range languages {
		for _, key := range sqliteManagerLabelKeys {
			if catalogs[lang.Code]["sqlite.manager."+key] == "" {
				t.Errorf("missing %s %s", lang.Code, key)
			}
		}
	}
}
func TestSQLiteManagerDelegatedRoutes(t *testing.T) {
	manage := userWith(t, "manage", map[string]webauth.Role{"shop": webauth.RoleManage})
	manage.PMA = true
	off := userWith(t, "off", map[string]webauth.Role{"shop": webauth.RoleFull})
	h, s, f := delegatedPanel(t, []webauth.User{manage, off}, []string{"shop", "blog"})
	calls := 0
	s.Call = func(req ctl.Request) (ctl.Response, error) {
		switch req.Op {
		case "services.status":
			return okAnswer(`[{"key":"sqlite","installed":true}]`)(req)
		case "db.sqlite.list":
			return okAnswer(`[{"ID":"db","Path":"/private/db"}]`)(req)
		case "db.sqlite.manager.read":
			calls++
			return okAnswer(`{"rows":[{"key":"1:digest","values":{"text":{"kind":"text","text":"<script>","editable":true}}}],"tableInfo":{"columns":[{"name":"text","dataType":"TEXT","pk":0}],"count":1},"hasMore":false}`)(req)
		default:
			return f.call(req)
		}
	}
	target := "/databases/sqlite/manage?site=shop&name=db"
	c := signIn(t, h, "off", delegatedPW)
	if w := do(h, "GET", target, nil, cookie(c)); w.Code != 403 {
		t.Fatalf("unprivileged page: %d", w.Code)
	}
	c = signIn(t, h, "manage", delegatedPW)
	w := do(h, "GET", target, nil, cookie(c))
	if w.Code != 200 || !strings.Contains(w.Body.String(), "mpn-sqliteadmin") {
		t.Fatalf("manager page: %d", w.Code)
	}
	w = do(h, "GET", "/databases/sqlite/session?site=shop&name=db", nil, cookie(c))
	var session struct{ CSRF string }
	if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &session) != nil || session.CSRF == "" {
		t.Fatalf("session: %d", w.Code)
	}
	form := url.Values{"site": {"blog"}, "name": {"db"}, "csrf": {session.CSRF}, "command": {"GetTable"}, "params": {`{"tableName":"items","limit":20}`}}
	if w = do(h, "POST", "/databases/sqlite/api", form, cookie(c)); w.Code != 403 || calls != 0 {
		t.Fatal("cross-site call")
	}
	form.Set("site", "shop")
	form.Set("csrf", "bad")
	if w = do(h, "POST", "/databases/sqlite/api", form, cookie(c)); w.Code != 403 || calls != 0 {
		t.Fatal("bad CSRF")
	}
	form.Set("csrf", session.CSRF)
	w = do(h, "POST", "/databases/sqlite/api", form, cookie(c))
	if w.Code != 200 || calls != 1 || strings.Contains(w.Body.String(), "1:digest") {
		t.Fatalf("scoped read failed: %d", w.Code)
	}
}

func TestSQLiteManagerAdvancedRoutes(t *testing.T) {
	manage := userWith(t, "manage", map[string]webauth.Role{"shop": webauth.RoleManage})
	manage.PMA = true
	h, s, f := delegatedPanel(t, []webauth.User{manage}, []string{"shop", "blog"})
	writes := 0
	s.Call = func(req ctl.Request) (ctl.Response, error) {
		switch req.Op {
		case "services.status":
			return okAnswer(`[{"key":"sqlite","installed":true}]`)(req)
		case "db.sqlite.list":
			return okAnswer(`[{"ID":"db","Path":"/private/db"}]`)(req)
		case "db.sqlite.manager.read":
			return okAnswer(`{"tables":[],"schemaKey":"raw-db-schema-key"}`)(req)
		case "db.sqlite.manager.write":
			writes++
			if req.Site != "shop" || req.Name != "db" || req.SQLiteManager.Command != "CreateTable" || req.SQLiteManager.Params.SchemaKey != "raw-db-schema-key" {
				t.Fatalf("bad scoped request: %#v", req)
			}
			return okAnswer(`{"status":"ok"}`)(req)
		default:
			return f.call(req)
		}
	}
	c := signIn(t, h, "manage", delegatedPW)
	w := do(h, "GET", "/databases/sqlite/session?site=shop&name=db", nil, cookie(c))
	var session struct{ CSRF string }
	if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &session) != nil || session.CSRF == "" {
		t.Fatalf("session %d", w.Code)
	}
	form := url.Values{"site": {"shop"}, "name": {"db"}, "csrf": {session.CSRF}, "command": {"ListTables"}, "params": {`{}`}}
	w = do(h, "POST", "/databases/sqlite/api", form, cookie(c))
	var response struct{ SchemaKey string }
	if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &response) != nil || response.SchemaKey == "" || strings.Contains(w.Body.String(), "raw-db-schema-key") {
		t.Fatalf("schema token: %d", w.Code)
	}
	form.Set("command", "CreateTable")
	params, _ := json.Marshal(map[string]any{"tableName": "items", "schemaKey": response.SchemaKey, "definitions": []map[string]string{{"name": "id", "type": "INTEGER"}}})
	form.Set("params", string(params))
	if w = do(h, "POST", "/databases/sqlite/api", form, cookie(c)); w.Code != 400 || writes != 0 {
		t.Fatal("write accepted on read route")
	}
	do(h, "POST", "/databases/sqlite/drop-schema", form, cookie(c))
	if writes != 0 {
		t.Fatal("create via deletion route")
	}
	form.Set("site", "blog")
	if w = do(h, "POST", "/databases/sqlite/schema", form, cookie(c)); w.Code != 403 || writes != 0 {
		t.Fatal("cross-site schema write")
	}
	form.Set("site", "shop")
	w = do(h, "POST", "/databases/sqlite/schema", form, cookie(c))
	if w.Code != 303 || writes != 1 {
		t.Fatalf("valid create: %d, %d", w.Code, writes)
	}
}
