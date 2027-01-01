package installer

import (
	"strings"
	"testing"
)

func TestAlpineUninstallPlan(t *testing.T) {
	for _, mode := range []string{UninstallAll, UninstallBackup} {
		p, err := AlpineUninstallPlan(mode, "/root/mpn-backups-20270101-120000")
		if err != nil {
			t.Fatal(err)
		}
		var args []string
		for _, s := range p {
			for _, a := range s.Actions {
				args = append(args, a.Args...)
			}
		}
		all := strings.Join(args, "\n")
		for _, want := range []string{"rc-service", "apk del", "mpn site", "/etc/ssh/mpn-lab.conf", "/etc/mpn-alpine-preview"} {
			if !strings.Contains(all, want) {
				t.Fatalf("missing %s", want)
			}
		}
		for _, bad := range []string{"systemctl", "apt-get", "dnf", "/etc/ssh/sshd_config", "apk del openssh", "rc-service sshd stop"} {
			if strings.Contains(all, bad) {
				t.Fatalf("unexpected %s", bad)
			}
		}
		if mode == UninstallBackup && p[1].Name != "back up every website" {
			t.Fatal("backup must precede destruction")
		}
	}
	if _, err := AlpineUninstallPlan("backup", "/tmp/wrong"); err == nil {
		t.Fatal("invalid backup destination accepted")
	}
}
