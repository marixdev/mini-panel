package acme

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"math/big"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func testChain(t *testing.T, notAfter time.Time) []byte {
	t.Helper()
	k, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	tpl := &x509.Certificate{SerialNumber: big.NewInt(0x1234567), Subject: pkix.Name{CommonName: "a.test"},
		NotBefore: notAfter.Add(-90 * 24 * time.Hour), NotAfter: notAfter, AuthorityKeyId: []byte{1, 2, 3, 4}}
	der, err := x509.CreateCertificate(rand.Reader, tpl, tpl, &k.PublicKey, k)
	if err != nil {
		t.Fatal(err)
	}
	return pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})
}

func TestCertID(t *testing.T) {
	id, err := certID(testChain(t, time.Now().Add(time.Hour)))
	if err != nil {
		t.Fatal(err)
	}
	// AKI 01020304 and serial 01234567, both base64url.
	if id != "AQIDBA.ASNFZw" {
		t.Fatalf("id = %q", id)
	}
}

func ariServer(t *testing.T, start time.Time) *httptest.Server {
	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/dir":
			w.Write([]byte(`{"renewalInfo":"` + srv.URL + `/ari"}`))
		case strings.HasPrefix(r.URL.Path, "/ari/AQIDBA.ASNFZw"):
			w.Write([]byte(`{"suggestedWindow":{"start":"` + start.UTC().Format(time.RFC3339) + `","end":"` + start.Add(time.Hour).UTC().Format(time.RFC3339) + `"}}`))
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(srv.Close)
	return srv
}

func TestShouldRenew(t *testing.T) {
	now := time.Now()
	chain := testChain(t, now.Add(60*24*time.Hour))
	ctx := context.Background()
	if ok, _ := ShouldRenew(ctx, ariServer(t, now.Add(-time.Minute)).URL+"/dir", chain, now, 30); !ok {
		t.Error("window began, want renew")
	}
	if ok, _ := ShouldRenew(ctx, ariServer(t, now.Add(48*time.Hour)).URL+"/dir", chain, now, 30); ok {
		t.Error("window in the future, want wait")
	}
	if ok, why := ShouldRenew(ctx, "http://127.0.0.1:1/dir", testChain(t, now.Add(10*24*time.Hour)), now, 30); !ok || why == "" {
		t.Error("10 days left must renew even when the CA is unreachable")
	}
	if ok, _ := ShouldRenew(ctx, "http://127.0.0.1:1/dir", chain, now, 30); ok {
		t.Error("60 days left and no ARI, want wait")
	}
}
