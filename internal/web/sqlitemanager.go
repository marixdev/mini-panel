package web

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"sync"
	"time"

	"mpn/internal/backup"
	"mpn/internal/ctl"
	"mpn/internal/site"
	"mpn/internal/sqlmanager"
	"mpn/internal/webauth"
)

type sqliteManagerView struct {
	Site, Name string
	Labels     map[string]string
}

var sqliteManagerSecret = sync.OnceValue(func() []byte {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		panic(err)
	}
	return b
})

// Keep the root/site workers bounded even if multiple users refresh together.
var sqliteManagerSlots = make(chan struct{}, 2)

func (s *Server) sqliteManagerPages(mux routeMux) {
	mux.HandleFunc("GET /databases/sqlite/manage", s.auth(s.sqliteManagerPage))
	mux.HandleFunc("GET /databases/sqlite/session", s.auth(s.sqliteManagerSession))
	mux.HandleFunc("POST /databases/sqlite/api", s.auth(s.sqliteManagerRead))
	mux.HandleFunc("POST /databases/sqlite/update-row", s.auth(s.sqliteManagerWrite("UpdateRow")))
	mux.HandleFunc("POST /databases/sqlite/delete-rows", s.auth(s.sqliteManagerWrite("DeleteRows")))
	mux.HandleFunc("POST /databases/sqlite/schema", s.auth(s.sqliteManagerWrite("CreateTable", "RenameTable", "AddColumn", "RenameColumn")))
	mux.HandleFunc("POST /databases/sqlite/drop-schema", s.auth(s.sqliteManagerWrite("DropTable", "DropColumn")))
	mux.HandleFunc("POST /databases/sqlite/insert-rows", s.auth(s.sqliteManagerWrite("InsertRows")))
}
func sqliteManagerURL(site, id, table string) string {
	return "/databases/sqlite/manage?" + url.Values{"site": {site}, "name": {id}, "table": {table}}.Encode()
}
func managerJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}
func managerError(w http.ResponseWriter, status int, key string) {
	managerJSON(w, status, map[string]string{"message": translatorForWriter(w)(key)})
}
func (s *Server) managerScope(siteName, id string) (string, bool) {
	if !site.ValidName(siteName) || !backup.ValidSQLiteID(id) || !s.sqliteOn() {
		return "", false
	}
	live, e := s.liveSiteGenerations()
	return live[siteName], e == nil && live[siteName] != ""
}
func (s *Server) managerExists(T translator, siteName, id string) bool {
	var list []sqliteRow
	if s.listText(T, ctl.Request{Op: "db.sqlite.list", Site: siteName}, &list) != "" {
		return false
	}
	for _, r := range list {
		if r.ID == id {
			return true
		}
	}
	return false
}
func (s *Server) sqliteManagerPage(w http.ResponseWriter, r *http.Request, ss webauth.Session) {
	T := translatorForWriter(w)
	siteName, id := r.URL.Query().Get("site"), r.URL.Query().Get("name")
	w.Header().Set("Cache-Control", "no-store")
	if _, ok := s.managerScope(siteName, id); !ok || !s.managerExists(T, siteName, id) {
		s.refuseTo(w, ss, siteTab(siteName, "databases"), "SQLite", T("sqlite.browser.error"))
		return
	}
	labels := map[string]string{}
	for _, key := range sqliteManagerLabelKeys {
		labels[key] = T("sqlite.manager." + key)
	}
	s.show(w, http.StatusOK, ss, view{Page: "sqlitemanager", SQLiteManager: &sqliteManagerView{Site: siteName, Name: id, Labels: labels}})
}
func (s *Server) sqliteManagerSession(w http.ResponseWriter, r *http.Request, ss webauth.Session) {
	siteName, id := r.URL.Query().Get("site"), r.URL.Query().Get("name")
	if _, ok := s.managerScope(siteName, id); !ok || !s.managerExists(translatorForWriter(w), siteName, id) {
		managerError(w, 404, "sqlite.browser.error")
		return
	}
	managerJSON(w, 200, map[string]any{"site": siteName, "name": id, "csrf": ss.CSRF, "canWrite": true, "language": writerLanguage(w)})
}

type managerKey struct {
	Row     string
	Expires int64
}

func managerMAC(session, siteName, id, generation, table string, payload []byte) []byte {
	h := hmac.New(sha256.New, sqliteManagerSecret())
	// Length-prefix via JSON, so even unusual SQLite identifiers cannot change the scope.
	scope, _ := json.Marshal([]string{session, siteName, id, generation, table})
	h.Write(scope)
	h.Write(payload)
	return h.Sum(nil)
}
func sealManagerKey(session, siteName, id, generation, table, row string) string {
	p, _ := json.Marshal(managerKey{row, time.Now().Add(15 * time.Minute).Unix()})
	return base64.RawURLEncoding.EncodeToString(p) + "." + base64.RawURLEncoding.EncodeToString(managerMAC(session, siteName, id, generation, table, p))
}
func openManagerKey(session, siteName, id, generation, table, token string) (string, bool) {
	if len(token) > 512 {
		return "", false
	}
	p, sig, ok := strings.Cut(token, ".")
	if !ok {
		return "", false
	}
	b, e := base64.RawURLEncoding.DecodeString(p)
	signature, e2 := base64.RawURLEncoding.DecodeString(sig)
	if e != nil || e2 != nil || !hmac.Equal(signature, managerMAC(session, siteName, id, generation, table, b)) {
		return "", false
	}
	var key managerKey
	if json.Unmarshal(b, &key) != nil || key.Row == "" || key.Expires < time.Now().Unix() {
		return "", false
	}
	return key.Row, true
}
func managerQuery(r *http.Request) (sqlmanager.Query, bool) {
	var q sqlmanager.Query
	raw := r.PostFormValue("params")
	if len(raw) > maxBody || raw == "" {
		return q, false
	}
	d := json.NewDecoder(strings.NewReader(raw))
	d.DisallowUnknownFields()
	if e := d.Decode(&q); e != nil {
		return q, false
	}
	// json.Valid rejects trailing values.
	return q, json.Valid([]byte(raw))
}
func (s *Server) sqliteManagerRead(w http.ResponseWriter, r *http.Request, ss webauth.Session) {
	siteName, id, command := r.PostFormValue("site"), r.PostFormValue("name"), r.PostFormValue("command")
	generation, ok := s.managerScope(siteName, id)
	if !ok {
		managerError(w, 404, "sqlite.browser.error")
		return
	}
	q, ok := managerQuery(r)
	if !ok || !sqlmanager.IsRead(command) {
		managerError(w, 400, "sqlite.manager.requestFailed")
		return
	}
	select {
	case sqliteManagerSlots <- struct{}{}:
		defer func() { <-sqliteManagerSlots }()
	default:
		managerError(w, 429, "sqlite.manager.requestFailed")
		return
	}
	req := ctl.Request{Op: "db.sqlite.manager.read", Site: siteName, Name: id, SQLiteManager: &sqlmanager.Request{Command: command, Params: q}}
	resp, e := s.askText(translatorForWriter(w), req)
	if e != nil || !resp.OK {
		managerError(w, 400, "sqlite.browser.error")
		return
	}
	if command == "ListTables" {
		var list struct {
			Tables    []string `json:"tables"`
			SchemaKey string   `json:"schemaKey,omitempty"`
		}
		if json.Unmarshal([]byte(resp.Output), &list) != nil || list.Tables == nil {
			managerError(w, 502, "sqlite.browser.error")
			return
		}
		if list.SchemaKey != "" {
			list.SchemaKey = sealManagerKey(s.sessionToken(r), siteName, id, generation, "", list.SchemaKey)
		}
		managerJSON(w, 200, list)
		return
	}
	if command == "ExportRows" {
		var out sqlmanager.Export
		if json.Unmarshal([]byte(resp.Output), &out) != nil || out.Format != "mpn-sqlite-v1" || out.Rows == nil {
			managerError(w, 502, "sqlite.browser.error")
			return
		}
		managerJSON(w, 200, out)
		return
	}
	var p sqlmanager.Page
	if json.Unmarshal([]byte(resp.Output), &p) != nil || p.Rows == nil || p.TableInfo.Columns == nil {
		managerError(w, 502, "sqlite.browser.error")
		return
	}
	for i := range p.Rows {
		if p.Rows[i].Key != nil {
			key := sealManagerKey(s.sessionToken(r), siteName, id, generation, q.TableName, *p.Rows[i].Key)
			p.Rows[i].Key = &key
		}
	}
	if p.TableInfo.SchemaKey != "" {
		p.TableInfo.SchemaKey = sealManagerKey(s.sessionToken(r), siteName, id, generation, q.TableName, p.TableInfo.SchemaKey)
	}
	managerJSON(w, 200, p)
}
func (s *Server) sqliteManagerWrite(commands ...string) func(http.ResponseWriter, *http.Request, webauth.Session) {
	return func(w http.ResponseWriter, r *http.Request, ss webauth.Session) {
		T := translatorForWriter(w)
		siteName, id, command := r.PostFormValue("site"), r.PostFormValue("name"), r.PostFormValue("command")
		generation, ok := s.managerScope(siteName, id)
		q, parsed := managerQuery(r)
		back := sqliteManagerURL(siteName, id, q.TableName)
		w.Header().Set("Cache-Control", "no-store")
		refuse := func() { s.refuseTo(w, ss, back, "SQLite", T("sqlite.edit.error")) }
		if !ok || !parsed || !slices.Contains(commands, command) {
			refuse()
			return
		}
		unwrap := func(k string) (string, bool) {
			return openManagerKey(s.sessionToken(r), siteName, id, generation, q.TableName, k)
		}
		if command == "UpdateRow" {
			q.Key, ok = unwrap(q.Key)
			if !ok || len(q.Changes) != 1 {
				refuse()
				return
			}
		} else if command == "DeleteRows" {
			if len(q.Keys) == 0 || len(q.Keys) > 50 {
				refuse()
				return
			}
			for i, k := range q.Keys {
				q.Keys[i], ok = unwrap(k)
				if !ok {
					refuse()
					return
				}
			}
		} else {
			table := q.TableName
			if command == "CreateTable" {
				table = ""
			}
			q.SchemaKey, ok = openManagerKey(s.sessionToken(r), siteName, id, generation, table, q.SchemaKey)
			if !ok {
				refuse()
				return
			}
		}
		select {
		case sqliteManagerSlots <- struct{}{}:
			defer func() { <-sqliteManagerSlots }()
		default:
			refuse()
			return
		}
		req := ctl.Request{Op: "db.sqlite.manager.write", Site: siteName, Name: id, Actor: s.clientAddr(r), SQLiteManager: &sqlmanager.Request{Command: command, Params: q}}
		resp, e := s.askText(T, req)
		if e != nil || !resp.OK {
			refuse()
			return
		}
		if command == "RenameTable" {
			back = sqliteManagerURL(siteName, id, q.NewName)
		} else if command == "DropTable" {
			back = sqliteManagerURL(siteName, id, "")
		}
		http.Redirect(w, r, back, http.StatusSeeOther)
	}
}

var sqliteManagerLabelKeys = []string{"title", "back", "loading", "tables", "select", "empty", "viewOnly", "rows", "filter", "add", "apply", "clear", "column", "value", "operator", "previous", "next", "refresh", "limit", "edit", "save", "cancel", "delete", "confirm", "noRows", "type", "data", "structure", "nullValue", "selectRow", "error", "invalid", "key", "truncated", "requestFailed", "oversize", "invalidPage", "invalidSelection", "invalidChange", "expired", "retry", "noJS", "createTable", "insertRow", "changeSchema", "importJSON", "exportJSON", "importData", "exportData", "format", "chooseDataFile", "csvHint", "sqlHint", "csvExportHint", "transferInvalid", "tableName", "newName", "addColumn", "renameTable", "renameColumn", "dropColumn", "dropTable", "notNull", "unique", "defaultValue", "useDefault", "typeName", "schemaWarning", "chooseFile", "importHint", "offset", "exportHint", "exportMore", "exportDone"}
