package installer

import (
	"strings"
	"testing"

	"mpn/internal/tune"
)

func TestAlpinePostgresPlan(t *testing.T) {
	profile := tune.New(tune.Input{RAMMB: 512, CPUs: 1})
	for _, v := range []string{"17", "18"} {
		p, err := AlpinePostgresPlan(v, profile)
		if err != nil {
			t.Fatal(err)
		}
		s := p.String()
		for _, step := range p {
			for _, action := range step.Actions {
				s += "\n" + action.Content + "\n" + strings.Join(action.Args, " ")
			}
		}
		for _, want := range []string{"postgresql" + v, "rc-service", "rc-update", "scram-sha-256", "listen_addresses", "auto_setup=no", "install -d -o postgres -g postgres -m 0700 /var/lib/postgresql"} {
			if !strings.Contains(s, want) {
				t.Errorf("version %s: plan lacks %s", v, want)
			}
		}
		if strings.Contains(s, "systemctl") {
			t.Fatal("OpenRC plan uses systemd")
		}
	}
	if _, err := AlpinePostgresPlan("19", profile); err == nil {
		t.Fatal("accepted unsupported major")
	}
	if _, err := AlpinePostgresPlan("18", tune.New(tune.Input{RAMMB: 256, CPUs: 1})); err == nil {
		t.Fatal("accepted low-memory profile")
	}
}
