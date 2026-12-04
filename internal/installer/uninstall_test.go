package installer

import (
	"strings"
	"testing"
)

func TestUninstallWithABackupBacksUpBeforeDeletingAnything(t *testing.T) {
	p, err := UninstallPlan(UninstallBackup, "/root/mpn-backups-20261204-120000", false)
	if err != nil {
		t.Fatal(err)
	}
	first := strings.Join(p[0].Actions[0].Args, " ")
	if first != mpnBinary+" backup create -all -apply" || !strings.Contains(p[0].Actions[1].Args[2], "set -e") {
		t.Errorf("the backup must come first and must not be best effort: %q", first)
	}
	txt := planText(p)
	for _, want := range []string{"mv /var/backups/mpn '/root/mpn-backups-20261204-120000'", "backup.key", "nft delete table inet mpn",
		"$5 ~ /^mpn site [a-z0-9-]+$/", "apt-mark unhold nginx", "apt-get -o DPkg::Lock::Timeout=300 purge -y $p", "/var/lib/postgresql", "/etc/mpn"} {
		if !strings.Contains(txt, want) {
			t.Errorf("plan lacks %q", want)
		}
	}
	if last := p[len(p)-1].Actions[0].Args; last[0] != "rm" || last[2] != mpnBinary {
		t.Errorf("the program goes last: %v", last)
	}
	for _, keep := range []string{"/etc/ssh/sshd_config.d/00-mpn-port.conf", "/swapfile", "/home "} {
		if strings.Contains(txt, keep) {
			t.Errorf("%s must stay", keep)
		}
	}
	if _, err := UninstallPlan(UninstallBackup, "/root/x; rm -rf /", false); err == nil {
		t.Error("a strange backup folder must be refused")
	}
	if _, err := UninstallPlan("some", "", false); err == nil {
		t.Error("an unknown mode must be refused")
	}
}

func TestUninstallAllHasNoBackupAndKnowsTheRHELFamily(t *testing.T) {
	p, err := UninstallPlan(UninstallAll, "", true)
	if err != nil {
		t.Fatal(err)
	}
	txt := planText(p)
	if strings.Contains(txt, "backup create") || !strings.Contains(txt, "/var/backups/mpn") {
		t.Error("mode all makes no backup and deletes the old ones")
	}
	if !strings.Contains(txt, "dnf -q versionlock delete nginx") || !strings.Contains(txt, "semodule -r mpn_panel") {
		t.Errorf("EL plan:\n%s", txt)
	}
}
