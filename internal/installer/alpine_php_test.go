package installer

import (
	"strings"
	"testing"

	"mpn/internal/distro"
	"mpn/internal/tune"
)

func TestNativeAlpinePHPInstallPlans(t *testing.T) {
	for _, v := range distro.AlpineNativePHPVersions() {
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
	if _, err := AlpinePHPPlan("7.5", tune.New(tune.Input{})); err == nil {
		t.Fatal("unknown PHP must not be offered")
	}
}

func TestSourceAlpinePHPInstallPlans(t *testing.T) {
	for _, v := range distro.AlpinePHPVersions() {
		if !distro.AlpineSourcePHP(v) {
			continue
		}
		f := distro.Alpine
		p, err := AlpinePHPPlan(v, tune.New(tune.Input{RAMMB: 512, CPUs: 1}))
		if err != nil {
			t.Fatal(err)
		}
		s := p.String()
		for _, step := range p {
			for _, a := range step.Actions {
				s += "\n" + strings.Join(a.Args, " ")
			}
		}
		for _, want := range []string{alpinePHPSourceRelease, "/opt/mpn/php/" + v + "/etc/conf.d/99-mpn-opcache.ini", "/etc/init.d/" + f.PHPService(v)} {
			if !strings.Contains(s, want) {
				t.Errorf("PHP %s missing %s", v, want)
			}
		}
		if strings.Contains(s, "rc-service") || strings.Contains(s, "rc-update add") {
			t.Errorf("install must not enable unused FPM: %s", s)
		}
		for _, arch := range []string{"amd64", "arm64"} {
			pin, ok := alpinePHPSourcePins[v+"/"+arch]
			if !ok || len(pin.archive) != 64 || len(pin.libraries) != 64 {
				t.Errorf("missing pin for %s/%s", v, arch)
			}
		}
	}
}
