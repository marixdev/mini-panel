package installer

import (
	"strings"
	"testing"

	"mpn/internal/distro"
	"mpn/internal/tune"
)

func TestNativeAlpinePHPInstallPlans(t *testing.T) {
	for _, v := range distro.AlpinePHPVersions() {
		p, err := AlpinePHPPlan(v, tune.New(tune.Input{RAMMB: 512, CPUs: 1}))
		if err != nil {
			t.Fatal(err)
		}
		txt := p.String()
		prefix := "php" + strings.ReplaceAll(v, ".", "")
		for _, want := range []string{prefix + "-fpm", prefix + "-sqlite3", prefix + "-pdo_sqlite", "/etc/" + prefix + "/conf.d/99-mpn-opcache.ini"} {
			if !strings.Contains(txt, want) {
				t.Errorf("PHP %s missing %s", v, want)
			}
		}
		if strings.Contains(txt, "systemctl") || strings.Contains(txt, "rc-service") {
			t.Errorf("install plan must not start FPM: %s", txt)
		}
		if v == "8.5" && strings.Contains(txt, prefix+"-opcache") {
			t.Fatal("PHP 8.5 has built-in OPcache")
		}
	}
	if _, err := AlpinePHPPlan("7.4", tune.New(tune.Input{})); err == nil {
		t.Fatal("legacy PHP must not be offered through apk")
	}
}
