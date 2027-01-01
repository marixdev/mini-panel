package installer_test

import (
	"os"
	"testing"

	"mpn/internal/executor"
	"mpn/internal/installer"
)

func TestAlpineLabPanelApply(t *testing.T) {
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
	p, err := installer.BuildAlpinePanel(string(raw), "/opt/test/mpn")
	if err != nil {
		t.Fatal(err)
	}
	if err := executor.Apply(p, &executor.OS{Out: os.Stdout}, os.Stdout); err != nil {
		t.Fatal(err)
	}
}
