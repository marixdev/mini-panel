package web

import (
	"net/http"
	"net/url"
	"path/filepath"
	"strings"
	"testing"
)

func TestTerminalSnippetsFollowTheAccountAcrossSessionsAndStayOnTheWebsite(t *testing.T) {
	var srv *Server
	h, _, first, csrf := setupWith(t, byOp(map[string]string{
		"site.list": strings.TrimSuffix(blogList, "]") + `,{"name":"shop","user":"blog"}]`,
	}), func(s *Server) {
		s.PasswdFile = passwdWith(t, "/bin/bash")
		s.Sessions.File = filepath.Join(t.TempDir(), "sessions.json")
		srv = s
	})
	account, err := srv.Account()
	if err != nil {
		t.Fatal(err)
	}
	token, secondSession := srv.Sessions.Create(account.User, false)
	second := &http.Cookie{Name: first.Name, Value: token}
	path := "/sites/blog/terminal/snippets"
	form := url.Values{
		"csrf": {csrf}, "action": {"add"}, "id": {"1-2-3-4"}, "title": {"Changes"}, "command": {"git diff"},
	}
	if w := do(h, "POST", path, form); w.Code != http.StatusSeeOther {
		t.Fatalf("unauthenticated write: %d", w.Code)
	}
	if w := do(h, "POST", path, form, cookie(second)); w.Code != http.StatusForbidden {
		t.Fatalf("write with a different session's token: %d", w.Code)
	}
	if w := do(h, "POST", path, form, cookie(first)); w.Code != http.StatusOK {
		t.Fatalf("save: %d %s", w.Code, w.Body)
	}
	fresh := srv.Handler()
	if w := do(fresh, "GET", path, nil, cookie(second)); w.Code != http.StatusOK ||
		!strings.Contains(w.Body.String(), "git diff") || w.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("read from new session: %d %s", w.Code, w.Body)
	}
	if w := do(fresh, "GET", "/sites/shop/terminal/snippets", nil, cookie(second)); w.Code != http.StatusOK || w.Body.String() != "[]\n" {
		t.Fatalf("different site's list: %d %s", w.Code, w.Body)
	}
	form.Set("csrf", secondSession.CSRF)
	form.Set("action", "edit")
	form.Set("command", "git diff\n")
	if w := do(fresh, "POST", path, form, cookie(second)); w.Code != http.StatusBadRequest {
		t.Fatalf("multiline edit: %d", w.Code)
	}
	form.Set("command", "git status")
	if w := do(fresh, "POST", path, form, cookie(second)); w.Code != http.StatusOK || !strings.Contains(w.Body.String(), "git status") {
		t.Fatalf("edit: %d %s", w.Code, w.Body)
	}
	form.Set("action", "delete")
	if w := do(fresh, "POST", path, form, cookie(second)); w.Code != http.StatusOK || w.Body.String() != "[]\n" {
		t.Fatalf("delete: %d %s", w.Code, w.Body)
	}
}
