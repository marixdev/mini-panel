package community

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestActivation(t *testing.T) {
	pub, priv, _ := ed25519.GenerateKey(rand.Reader)
	var wantProof string
	ready := false
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body map[string]string
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Error(err)
			w.WriteHeader(400)
			return
		}
		switch r.URL.Path {
		case path + "begin":
			wantProof = body["proof"]
			json.NewEncoder(w).Encode(map[string]any{"code": strings.Repeat("a", 32), "masked": "192.***.***.42", "expires": time.Now().Add(time.Minute).UnixMilli()})
		case path + "poll":
			if proof(body["secret"]) != wantProof {
				t.Error("invalid proof")
			}
			if !ready {
				json.NewEncoder(w).Encode(map[string]string{"status": "pending"})
				return
			}
			payload, _ := json.Marshal(license{Version: 1, ID: strings.Repeat("b", 64), UID: 7, CDKey: "MPN-ABCDE-12345-ABCDE-12345", Proof: wantProof})
			json.NewEncoder(w).Encode(map[string]string{"status": "active", "payload": base64.RawURLEncoding.EncodeToString(payload), "signature": base64.RawURLEncoding.EncodeToString(ed25519.Sign(priv, payload)), "token": strings.Repeat("c", 64)})
		default:
			t.Error("unexpected path")
			w.WriteHeader(404)
		}
	}))
	defer server.Close()
	c := &Client{file: filepath.Join(t.TempDir(), "activation.json"), key: pub, origin: server.URL, http: server.Client()}
	if err := c.Require(); err != nil {
		t.Fatal(err)
	}
	if err := c.Begin(context.Background(), "Alpine Linux"); err != nil {
		t.Fatal(err)
	}
	if err := c.Poll(context.Background()); err != nil {
		t.Fatal(err)
	}
	if v, _ := c.Status(); v.Active || !v.Required || v.Code == "" {
		t.Fatalf("unexpected pending status: %+v", v)
	}
	ready = true
	if err := c.Poll(context.Background()); err != nil {
		t.Fatal(err)
	}
	// Reconnecting preserves the valid receipt until the new approval is ready.
	ready = false
	if err := c.Begin(context.Background(), "Alpine Linux"); err != nil {
		t.Fatal(err)
	}
	if v, _ := c.Status(); !v.Active || v.Code == "" {
		t.Fatalf("reconnect lost active receipt or pending code: %+v", v)
	}
	if err := c.Poll(context.Background()); err != nil {
		t.Fatal(err)
	}
	ready = true
	if err := c.Poll(context.Background()); err != nil {
		t.Fatal(err)
	}
	if v, _ := c.Status(); !v.Active || v.Code != "" {
		t.Fatalf("reconnect did not finish: %+v", v)
	}
	server.Close()
	if v, _ := c.Status(); !v.Active || v.CDKey == "" {
		t.Fatalf("offline verification failed: %+v", v)
	}
	info, err := os.Stat(c.file)
	if err != nil || info.Mode().Perm() != 0600 {
		t.Fatal("bad permissions")
	}
	v, _ := c.read()
	v.Receipt.Signature = base64.RawURLEncoding.EncodeToString(make([]byte, 64))
	c.write(v)
	if status, _ := c.Status(); status.Active {
		t.Fatal("forged receipt accepted")
	}
}

func TestCommunityOrigin(t *testing.T) {
	oldOrigin, oldKey := Origin, PublicKey
	defer func() { Origin, PublicKey = oldOrigin, oldKey }()
	pub, _, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	PublicKey = base64.RawURLEncoding.EncodeToString(pub)
	for _, origin := range []string{"https://mpanel.biz", previewOrigin} {
		Origin = origin
		c := New(filepath.Join(t.TempDir(), "activation.json"))
		if c == nil {
			t.Fatalf("valid origin rejected: %s", origin)
		}
		status, err := c.Status()
		if err != nil || status.Origin != origin {
			t.Fatalf("unexpected origin: %+v, %v", status, err)
		}
	}
	Origin = "https://example.org"
	if New(filepath.Join(t.TempDir(), "activation.json")) != nil {
		t.Fatal("untrusted origin accepted")
	}
}
