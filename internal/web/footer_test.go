package web

import (
	"os"
	"path/filepath"
	"testing"
)

func TestFooterOSNameUsesDebianPointRelease(t *testing.T) {
	for _, tc := range []struct{ name, metadata, point, want string }{
		{"debian", "ID=debian\nVERSION_ID=13\nPRETTY_NAME=\"Debian GNU/Linux 13 (trixie)\"\n", "13.2\n", "Debian 13.2"},
		{"older metadata", "ID=debian\nVERSION_ID=13\nPRETTY_NAME=\"Debian GNU/Linux 13 (trixie)\"\n", "12.11\n", "Debian 13"},
		{"testing build", "ID=debian\nVERSION_ID=13\nPRETTY_NAME=\"Debian GNU/Linux 13 (trixie)\"\n", "trixie/sid\n", "Debian 13"},
		{"other distribution", "ID=ubuntu\nVERSION_ID=24.04\nPRETTY_NAME=\"Ubuntu 24.04 LTS\"\n", "13.2\n", "Ubuntu 24.04 LTS"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			releasePath := filepath.Join(dir, "os-release")
			if err := os.WriteFile(releasePath, []byte(tc.metadata), 0600); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(dir, "debian_version"), []byte(tc.point), 0600); err != nil {
				t.Fatal(err)
			}
			if got, _ := osRelease(releasePath); got != tc.want {
				t.Errorf("osRelease name = %q, want %q", got, tc.want)
			}
		})
	}
}
