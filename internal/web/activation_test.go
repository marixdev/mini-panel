package web

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"net/http"
	"net/url"
	"path/filepath"
	"strings"
	"testing"

	"mpn/internal/community"
)

func TestActivationGateNewInstall(t *testing.T) {
	pub, _, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	old := community.PublicKey
	community.PublicKey = base64.RawURLEncoding.EncodeToString(pub)
	t.Cleanup(func() { community.PublicKey = old })
	s := newServer()
	s.Activation = community.New(filepath.Join(t.TempDir(), "activation.json"))
	if s.Activation == nil {
		t.Fatal("missing activation client")
	}
	h := s.Handler()
	c := cookieNamed(login(h, goodPW), "mpn")
	if c == nil {
		t.Fatal("missing session")
	}
	if w := do(h, http.MethodGet, "/", nil, cookie(c)); w.Code != http.StatusOK {
		t.Fatalf("existing installation gated: %d", w.Code)
	}
	if err = s.Activation.Require(); err != nil {
		t.Fatal(err)
	}
	if w := do(h, http.MethodGet, "/", nil, cookie(c)); w.Code != http.StatusSeeOther || w.Header().Get("Location") != "/activation" {
		t.Fatalf("new installation not gated: %d", w.Code)
	}
	w := do(h, http.MethodGet, "/activation", nil, cookie(c))
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), "Kích hoạt Mini Panel") {
		t.Fatalf("missing activation UI: %d", w.Code)
	}
	if w := do(h, http.MethodPost, "/activation/begin", url.Values{}, cookie(c)); w.Code != http.StatusForbidden {
		t.Fatalf("activation without csrf: %d", w.Code)
	}
	if w := do(h, http.MethodGet, "/activation", nil); w.Code != http.StatusSeeOther || w.Header().Get("Location") != "/login" {
		t.Fatal("unauthenticated activation UI")
	}
}
