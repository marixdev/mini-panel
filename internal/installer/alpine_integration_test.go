package installer_test

import (
	"os"
	"testing"

	"mpn/internal/executor"
	"mpn/internal/installer"
	"mpn/internal/tune"
)

// This test changes packages and services, so only run in a disposable Docker
// container with explicit opt-in. The ordinary Go suite always skips it.
func TestAlpineLabApply(t *testing.T) {
	if os.Getenv("MPN_ALPINE_LAB") != "1" {
		t.Skip("requires disposable Alpine container")
	}
	if _, err := os.Stat("/.dockerenv"); err != nil || os.Geteuid() != 0 {
		t.Fatal("refusing to apply outside a root Docker test container")
	}
	raw, err := os.ReadFile("/etc/os-release")
	if err != nil {
		t.Fatal(err)
	}
	version, engine := "8.4", "mariadb"
	if selected := os.Getenv("MPN_ALPINE_BASE_PHP"); selected != "" {
		version, engine = selected, "none"
	}
	p, err := installer.BuildAlpineBase(string(raw), version, engine, tune.New(tune.Input{RAMMB: 512, CPUs: 1}))
	if err != nil {
		t.Fatal(err)
	}
	if err := executor.Apply(p, &executor.OS{Out: os.Stdout}, os.Stdout); err != nil {
		t.Fatal(err)
	}
}
