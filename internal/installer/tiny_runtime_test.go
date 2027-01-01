package installer

import (
	"strings"
	"testing"

	"mpn/internal/osinfo"
	"mpn/internal/tune"
)

func TestTinyInstallerRuntimeAndCron(t *testing.T) {
	for _, ram := range []int{128, 256, 512} {
		p, err := Build(Options{
			Target:  osinfo.Target{ID: "debian", Version: "13", Codename: "trixie"},
			Profile: tune.New(tune.Input{RAMMB: ram, CPUs: 1}),
		})
		if err != nil {
			t.Fatal(err)
		}
		var base, step string
		for _, s := range p {
			if s.Name == "base packages" {
				for _, a := range s.Actions {
					base += strings.Join(a.Args, " ") + "\n"
				}
			}
			if s.Name == "tiny systemd runtime capacity" {
				step = s.Name
			}
		}
		if ram == 128 && (len(p) == 0 || p[0].Name != step || step == "") {
			t.Fatal("tiny /run adjustment must run before any package action")
		}
		if ram != 128 && step != "" {
			t.Fatalf("unexpected /run adjustment on %d MiB", ram)
		}
		cron := strings.Contains(base, "enable --now cron")
		if cron != (ram == 512) {
			t.Fatalf("unexpected cron policy on %d MiB: %s", ram, base)
		}
		if ram < 512 && !strings.Contains(base, "--no-install-recommends") {
			t.Fatalf("limited profile pulls recommendations: %s", base)
		}
	}
}
