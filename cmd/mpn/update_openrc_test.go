package main

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"mpn/internal/distro"
)

func TestUpdateRestartCommands(t *testing.T) {
	for _, tc := range []struct {
		family distro.Family
		want [][]string
	}{
		{distro.Alpine, [][]string{{"rc-service", "mpn-root", "restart"}, {"rc-service", "mpn-web", "restart"}}},
		{distro.EL, [][]string{{"systemctl", "restart", "mpn-root", "mpn-web"}}},
	} {
		if got := updateRestartCommands(tc.family); !reflect.DeepEqual(got, tc.want) {
			t.Fatalf("restart commands = %v, want %v", got, tc.want)
		}
	}
}

func TestUpdateStreamCopy(t *testing.T) {
	dir := t.TempDir()
	from, to := filepath.Join(dir, "source"), filepath.Join(dir, "dest")
	if err := os.WriteFile(from, []byte("candidate"), 0600); err != nil { t.Fatal(err) }
	if err := os.WriteFile(to, []byte("old"), 0600); err != nil { t.Fatal(err) }
	if err := copyFile(from, to); err != nil { t.Fatal(err) }
	got, err := os.ReadFile(to)
	if err != nil || string(got) != "candidate" { t.Fatalf("copyFile = %q, %v", got, err) }
	if err := copyFile(filepath.Join(dir, "missing"), to); err == nil { t.Fatal("accepted missing source") }
	got, _ = os.ReadFile(to)
	if string(got) != "candidate" { t.Fatal("failed copy damaged destination") }
}
