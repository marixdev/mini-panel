package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"mpn/internal/localdns"
)

func TestAgentNamedConfig(t *testing.T) {
	check, err := exec.LookPath("named-checkconf")
	if err != nil {
		t.Skip("named-checkconf unavailable")
	}
	var state localdns.State
	c, _, err := state.EnrollAgent("192.0.2.2")
	if err != nil {
		t.Fatal(err)
	}
	e := localdns.Enrollment{Catalog: c.Name, Secret: c.Secret, Primary: "192.0.2.1"}
	for _, el := range []bool{false, true} {
		p := dnsPlatform(el)
		dir := t.TempDir()
		config, err := e.AgentConfig(dir, p.pidFile)
		if err != nil {
			t.Fatal(err)
		}
		path := filepath.Join(dir, "named.conf")
		if err := os.WriteFile(path, []byte(config), 0600); err != nil {
			t.Fatal(err)
		}
		if out, err := exec.Command(check, path).CombinedOutput(); err != nil {
			t.Fatalf("BIND rejected the agent configuration (RPM=%v): %v\n%s", el, err, out)
		}
	}
}

func TestPrepareDirRepairsRestrictedPermissions(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "named-config")
	if err := os.Mkdir(dir, 0700); err != nil {
		t.Fatal(err)
	}
	if err := prepareDir(dir, os.Getuid(), os.Getgid()); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(dir)
	if err != nil {
		t.Fatal(err)
	}
	if got := info.Mode().Perm(); got != 0750 {
		t.Fatalf("directory permissions = %o, want 750", got)
	}
}
