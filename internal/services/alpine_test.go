package services

import (
	"slices"
	"testing"
)

func TestAlpineServiceAllowlist(t *testing.T) {
	state := func(name string) (string, string) { return name, "active" }
	items := AlpineStatus(state)
	if len(items) != 15 {
		t.Fatalf("expected 15 ported services: %+v", items)
	}
	for _, it := range items {
		if !it.Active || it.Installable || it.Removable || !it.Installed {
			t.Fatalf("unexpected item: %+v", it)
		}
	}
	p, err := AlpineControl("nginx", Restart, state)
	if err != nil || len(p) != 1 || len(p[0].Actions) != 2 {
		t.Fatalf("restart plan: %v %v", p, err)
	}
	if !slices.Equal(p[0].Actions[0].Args, []string{"rc-service", "nginx", "checkconfig"}) ||
		!slices.Equal(p[0].Actions[1].Args, []string{"rc-service", "nginx", "restart"}) {
		t.Fatalf("nginx must be checked before restart: %v", p)
	}
	for _, c := range [][2]string{{"nginx", Stop}, {"ssh", Stop}, {"php-7.5", Start}, {"database", Reload}, {"../nginx", Restart}} {
		if _, err := AlpineControl(c[0], c[1], state); err == nil {
			t.Errorf("accepted unported action: %v", c)
		}
	}
	missing := func(name string) (string, string) { return "", "" }
	for _, it := range AlpineStatus(missing) {
		if it.Key == Postgres && (!it.Installable || it.DefaultSeries != "18" || !slices.Equal(it.Series, PGSeries)) {
			t.Fatalf("incorrect PostgreSQL install row: %+v", it)
		}
	}
	if _, err := AlpineControl("database", Start, missing); err == nil {
		t.Error("accepted absent service")
	}
}
