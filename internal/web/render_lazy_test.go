package web

import (
	"crypto/sha256"
	"encoding/hex"
	"testing"
)

// Lazy registration must not hide a malformed page or embedded asset from CI.
func TestAllLazyPageTemplatesAndAssets(t *testing.T) {
	for name, p := range pages {
		first := p.load()
		if first == nil || first.Lookup(shellName[p.shell]) == nil {
			t.Fatalf("missing shell for page %s", name)
		}
		if first != p.load() {
			t.Fatalf("template %s was parsed twice", name)
		}
		if _, err := first.Clone(); err != nil {
			t.Fatalf("clone page %s: %v", name, err)
		}
	}
	for name, f := range assetFiles {
		body, err := assetFS.ReadFile(f.path)
		if err != nil {
			t.Fatal(err)
		}
		sum := sha256.Sum256(body)
		if got, want := assetVersion(name), hex.EncodeToString(sum[:4]); got != want {
			t.Fatalf("asset %s: %q != %q", name, got, want)
		}
	}
}
