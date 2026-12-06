package main

import (
	"os"
	"os/user"
	"path/filepath"
	"testing"
)

func TestAllowACMETraversal(t *testing.T) {
	current, err := user.Current()
	if err != nil {
		t.Fatal(err)
	}
	group, err := user.LookupGroupId(current.Gid)
	if err != nil {
		t.Fatal(err)
	}
	state := filepath.Join(t.TempDir(), "mpn")
	for _, tc := range []struct{ before, after os.FileMode }{
		{0o700, 0o710},
		{0o710, 0o710},
		{0o755, 0o755},
	} {
		if err := os.MkdirAll(state, 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.Chmod(state, tc.before); err != nil {
			t.Fatal(err)
		}
		if err := allowACMETraversal(state, group.Name); err != nil {
			t.Fatal(err)
		}
		info, err := os.Stat(state)
		if err != nil {
			t.Fatal(err)
		}
		if got := info.Mode().Perm(); got != tc.after {
			t.Errorf("mode after applying to %04o: got %04o, want %04o", tc.before, got, tc.after)
		}
	}
}
