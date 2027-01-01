package web

import (
	"testing"

	"mpn/internal/distro"
	"mpn/internal/phpmodules"
)

func TestIonCubePlatformLimits(t *testing.T) {
	for _, tc := range []struct {
		f                   distro.Family
		arch, version, want string
	}{
		{distro.EL, "arm64", "7.2", "ioncube.elarm"},
		{distro.EL, "arm64", "7.3", "ioncube.elarm"},
		{distro.EL, "arm64", "7.4", "ioncube.elarm"},
		{distro.EL, "amd64", "7.2", ""},
		{distro.EL, "arm64", "8.1", ""},
		{distro.EL, "amd64", "8.0", "ioncube.php80"},
		{distro.Alpine, "arm64", "8.5", "ioncube.alpinearm"},
		{distro.Alpine, "amd64", "5.6", "ioncube.alpinelegacy"},
		{distro.Alpine, "amd64", "7.1", ""},
	} {
		if got := ionCubePlatformLimit(tc.f, tc.arch, tc.version); got != tc.want {
			t.Errorf("%+v: got %q", tc, got)
		}
	}
}

func TestOverviewIonCubeNotice(t *testing.T) {
	o := &overview{}
	o.PHPVersion = "8.4"
	o.Extensions = []extensionField{{Item: phpmodules.Item{ID: "ioncube", Reason: "no_compatible_loader"}}}
	if got := overviewIonCubeLimit(o, distro.EL, "amd64"); got != "ioncube.noloader" {
		t.Fatalf("missing runtime warning: %q", got)
	}
	o.PHPVersion = "7.2"
	o.Extensions[0].CanSet = true
	if got := overviewIonCubeLimit(o, distro.EL, "arm64"); got != "" {
		t.Fatalf("real catalog must override forecast: %q", got)
	}
}
