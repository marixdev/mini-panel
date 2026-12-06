package staticdeploy

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestStage(t *testing.T) {
	for _, tt := range []struct {
		name, path string
		mode       os.FileMode
		badDigest  bool
		wantError  bool
	}{
		{name: "valid", path: "assets/app.css"},
		{name: "escape", path: "../escape", wantError: true},
		{name: "symlink", path: "link", mode: os.ModeSymlink | 0o777, wantError: true},
		{name: "digest", path: "app.css", badDigest: true, wantError: true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var data bytes.Buffer
			archive := zip.NewWriter(&data)
			for name, mode := range map[string]os.FileMode{"index.html": 0o644, tt.path: tt.mode} {
				header := &zip.FileHeader{Name: name}
				header.SetMode(mode)
				entry, err := archive.CreateHeader(header)
				if err != nil {
					t.Fatal(err)
				}
				if _, err := entry.Write([]byte("test")); err != nil {
					t.Fatal(err)
				}
			}
			if err := archive.Close(); err != nil {
				t.Fatal(err)
			}
			digest := fmt.Sprintf("%x", sha256.Sum256(data.Bytes()))
			if tt.badDigest {
				digest = fmt.Sprintf("%064d", 0)
			}
			base := t.TempDir()
			staging := filepath.Join(base, "staging")
			if err := os.Mkdir(staging, 0o700); err != nil {
				t.Fatal(err)
			}
			_, err := Stage(&data, staging, digest, Limits{4096, 4096, 8})
			if (err != nil) != tt.wantError {
				t.Fatalf("Stage error = %v", err)
			}
			if _, err := os.Stat(filepath.Join(base, "escape")); !os.IsNotExist(err) {
				t.Fatal("archive escaped staging")
			}
		})
	}
}
