package installer

import (
	"slices"
	"testing"

	"mpn/internal/distro"
)

func TestSQLitePlanUsesNativePackageManager(t *testing.T) {
	for _, tc := range []struct {
		f   distro.Family
		pkg string
	}{
		{distro.Debian, "sqlite3"},
		{distro.EL, "sqlite"},
		{distro.Alpine, "sqlite"},
	} {
		p, err := SQLitePlan(tc.f)
		if err != nil || len(p) != 1 || len(p[0].Actions) != 3 {
			t.Fatalf("bad plan: %v %v", p, err)
		}
		if !slices.Equal(p[0].Actions[1].Args, tc.f.InstallCommand(tc.pkg)) {
			t.Fatalf("wrong install command: %v", p)
		}
		if !slices.Equal(p[0].Actions[2].Args, []string{"/usr/bin/sqlite3", "--version"}) {
			t.Fatalf("missing CLI verification: %v", p)
		}
	}
	if _, err := SQLitePlan(distro.Family(99)); err == nil {
		t.Fatal("unknown family must be refused")
	}
}
