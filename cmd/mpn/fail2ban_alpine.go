package main

import (
	"fmt"
	"os"
	"os/exec"
	"strings"

	"mpn/internal/installer"
	"mpn/internal/security"
)

// Only the root-managed panel log is trusted here. BusyBox syslog allows
// local processes to inject messages, so host SSH and site error logs are not
// automatically used for bans on Alpine. Do not change the host's sshd.
func alpineF2BConfig(ignore []string) (string, error) {
	trusted, err := security.ValidIgnore(ignore)
	if err != nil {
		return "", err
	}
	ign := append([]string{"127.0.0.0/8", "::1"}, trusted...)
	return "# Managed by Mini Panel\n[DEFAULT]\nignoreip = " + strings.Join(ign, " ") + "\nbanaction = nftables[table=mpn-f2b, chain=f2b-chain]\nbanaction_allports = nftables[table=mpn-f2b, chain=f2b-chain, type=allports]\nbantime = 1h\nfindtime = 10m\n\n[sshd]\nenabled = false\n\n[sshd-ddos]\nenabled = false\n\n[mpn-panel]\nenabled = true\nfilter = mpn-panel\nbackend = polling\nlogpath = /var/log/mpn-web.log\nport = 2610\nmaxretry = 5\n", nil
}

func alpineF2BPlan(ignore []string) (installer.Plan, error) {
	config, err := alpineF2BConfig(ignore)
	if err != nil {
		return nil, err
	}
	if !strings.Contains(config, "[mpn-panel]") {
		return nil, fmt.Errorf("missing managed jail")
	}
	return installer.Plan{{Name: "Install native Fail2ban", Actions: []installer.Action{
		installer.Run("apk", "add", "--no-cache", "fail2ban", "fail2ban-openrc", "nftables", "busybox-openrc"),
		installer.Run("sh", "-ec", `p=/var/log/mpn-web.log
test -f "$p" && test ! -L "$p" && test "$(stat -c %u "$p")" = 0
perm="$(stat -c %a "$p")"; test $((0$perm & 022)) = 0`),
		installer.WriteFile(security.PanelFilterFile, security.PanelFilter, 0644),
		installer.WriteFile(security.JailFile, config, 0644),
		installer.Run("fail2ban-client", "-t"),
		installer.Run("sh", "-ec", `config=$(fail2ban-client -d); jails=$(printf "%s\n" "$config" | grep -F "['add'," || true); test "$(printf "%s\n" "$jails" | grep -c .)" = 1; printf "%s\n" "$jails" | grep -Fq "['add', 'mpn-panel',"`),
		installer.Run("rc-update", "add", "fail2ban", "default"),
		installer.Run("sh", "-ec", "if rc-service fail2ban status >/dev/null 2>&1; then rc-service fail2ban restart; else rc-service fail2ban start; fi"),
		installer.Run("sh", "-ec", "for i in $(seq 1 15); do fail2ban-client ping >/dev/null 2>&1 && exit 0; sleep 1; done; exit 1"),
	}}}, nil
}

// An administrator may already run Fail2ban independently. Do not take over
// an enabled or running instance without a Mini Panel-managed jail file.
func alpineF2BManaged() bool {
	b, err := os.ReadFile(security.JailFile)
	return err == nil && strings.HasPrefix(string(b), "# Managed by Mini Panel\n")
}
func alpineF2BOwnership() error {
	if (exec.Command("rc-service", "fail2ban", "status").Run() == nil || openRCEnabled("fail2ban")) && !alpineF2BManaged() {
		return fmt.Errorf("an existing Fail2ban service is not managed by Mini Panel")
	}
	return nil
}
