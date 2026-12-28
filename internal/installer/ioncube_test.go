package installer

import (
	"strings"
	"testing"

	"mpn/internal/distro"
)

func TestIonCubeArchiveCompatibility(t *testing.T) {
	for _, tc := range []struct {
		f    distro.Family
		arch string
		v    string
		ok   bool
	}{
		{distro.Debian, "amd64", "5.6", true},
		{distro.EL, "arm64", "8.5", true},
		{distro.Alpine, "amd64", "8.4", true},
		{distro.Alpine, "arm64", "8.4", false},
		{distro.Alpine, "amd64", "7.0", false},
		{distro.Debian, "amd64", "8.0", false},
		{distro.Debian, "amd64", "../../etc", false},
	} {
		a, sha, member := ionCubeArchive(tc.f, tc.arch, tc.v)
		if (a != "") != tc.ok || (tc.ok && (len(sha) != 64 || !strings.HasSuffix(member, tc.v+".so"))) {
			t.Fatalf("unexpected archive for %+v: %q %q %q", tc, a, sha, member)
		}
	}
}
