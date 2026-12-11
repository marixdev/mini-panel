package web

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCloudflareDNSIsGlobalAndOffersExistingConnections(t *testing.T) {
	h, _, admin, _ := setupWith(t, sitePageAnswers(), func(s *Server) {
		dir := t.TempDir()
		s.Sessions.File = filepath.Join(dir, "sessions.json")
		row := siteRow{Name: "blog", User: "blog", Hostnames: []string{"blog.example.com"}}
		if err := os.WriteFile(legacyDNSPath(dir, row), []byte("private-existing-token"), 0600); err != nil {
			t.Fatal(err)
		}
	})
	w := do(h, "GET", "/dns", nil, cookie(admin))
	if w.Code != http.StatusOK {
		t.Fatalf("DNS: %d", w.Code)
	}
	body := w.Body.String()
	for _, want := range []string{`href="/dns"`, `name="token"`, `value="blog"`, `value="import"`} {
		if !strings.Contains(body, want) {
			t.Errorf("DNS page missing %q", want)
		}
	}
	if strings.Contains(body, "private-existing-token") {
		t.Fatal("legacy token exposed")
	}
	if w := do(h, "GET", "/sites/blog/cloudflare-dns", nil, cookie(admin)); w.Header().Get("Location") != "/dns" {
		t.Fatalf("old DNS URL did not redirect: %d", w.Code)
	}
	if w := do(h, "GET", "/dns", nil); w.Code != http.StatusSeeOther {
		t.Fatalf("anonymous DNS page: %d", w.Code)
	}
}
