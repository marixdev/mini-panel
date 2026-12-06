package staticdeploy

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestHTTPDeploymentKeepsLiveTreeOnFailure(t *testing.T) {
	dir := t.TempDir()
	r, err := Open(dir, Limits{4096, 4096, 8})
	if err != nil {
		t.Fatal(err)
	}
	h := r.Handler(sha256.Sum256([]byte("site-token")))
	send := func(token, html string, wrongDigest bool) int {
		t.Helper()
		var data bytes.Buffer
		z := zip.NewWriter(&data)
		f, _ := z.Create("index.html")
		_, _ = f.Write([]byte(html))
		if err := z.Close(); err != nil {
			t.Fatal(err)
		}
		digest := fmt.Sprintf("%x", sha256.Sum256(data.Bytes()))
		if wrongDigest {
			digest = fmt.Sprintf("%064d", 0)
		}
		req := httptest.NewRequest(http.MethodPost, "/", &data)
		req.Header.Set("Authorization", "Bearer "+token)
		req.Header.Set("X-Artifact-SHA256", digest)
		res := httptest.NewRecorder()
		h.ServeHTTP(res, req)
		return res.Code
	}
	check := func(want string) {
		t.Helper()
		b, err := os.ReadFile(filepath.Join(dir, "active", "root", "index.html"))
		if err != nil || string(b) != want {
			t.Fatalf("active content %q, error %v, want %q", b, err, want)
		}
	}
	for _, tc := range []struct {
		token, html, want string
		corrupt           bool
		code              int
	}{
		{"site-token", "first", "first", false, 201},
		{"other-token", "second", "first", false, 403},
		{"site-token", "second", "first", true, 422},
		{"site-token", "second", "second", false, 201},
		{"site-token", "first", "second", false, 200},
	} {
		if got := send(tc.token, tc.html, tc.corrupt); got != tc.code {
			t.Fatalf("upload status %d, want %d", got, tc.code)
		}
		check(tc.want)
	}
	if _, err := r.Rollback(); err != nil {
		t.Fatal(err)
	}
	check("first")
}
