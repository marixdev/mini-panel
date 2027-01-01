package mail

import (
	"fmt"
	"strings"

	"mpn/internal/distro"
	"mpn/internal/installer"
)

// The Alpine mail candidate uses native OpenRC services. It is not registered
// in the privileged web helper until SMTP, IMAP, DKIM and recovery pass CI.
func AlpineMailPackagesPlan(host string) (installer.Plan, error) {
	if distro.HostFamily() != distro.Alpine {
		return nil, fmt.Errorf("Alpine mail requires Alpine Linux")
	}
	if err := ValidDomain(host); err != nil {
		return nil, err
	}
	return installer.Plan{{Name: "Native Alpine mail packages", Actions: []installer.Action{
		installer.Run("apk", "add", "--no-cache", "postfix", "postfix-openrc", "dovecot", "dovecot-openrc", "dovecot-lmtpd", "opendkim", "openssl", "shadow", "busybox-openrc"),
		installer.Run("sh", "-ec", "postconf -m | grep -Fxq texthash; postconf -a | grep -Fxq dovecot; dovecot --version | grep -q '^2[.]4'"),
	}}}, nil
}

const alpineDKIMService = `#!/sbin/openrc-run
description="Mini Panel OpenDKIM"
command="/usr/sbin/opendkim"
command_args="-f -x /etc/opendkim.conf"
command_background=true
pidfile="/run/mpn-opendkim.pid"
depend() { need net; use logger; before postfix; }
start_pre() {
 checkpath -d -m 0750 -o opendkim:postfix /run/opendkim
 /usr/sbin/opendkim -n -x /etc/opendkim.conf
}
`

// reuse the validated mail state/config renderers; only replace platform
// actions. No packages or services belonging to another MTA are removed.
func AlpineMailSetupPlan(s State) (installer.Plan, error) {
	if distro.HostFamily() != distro.Alpine {
		return nil, fmt.Errorf("Alpine mail requires Alpine Linux")
	}
	s.Dovecot24 = true
	p, err := SetupPlan(s)
	if err != nil {
		return nil, err
	}
	for i := range p {
		var acts []installer.Action
		for _, a := range p[i].Actions {
			if len(a.Args) > 0 && a.Args[0] == "systemctl" {
				continue
			}
			if len(a.Args) == 3 && a.Args[0] == "sh" && strings.Contains(a.Args[2], "useradd --system") {
				a.Args[2] = "set -e; getent group vmail >/dev/null || groupadd --system vmail; getent passwd vmail >/dev/null || useradd --system --uid 5000 --gid vmail --home-dir /var/vmail --shell /sbin/nologin vmail; test \"$(id -u vmail)\" -ne 0; test \"$(getent group vmail | cut -d: -f3)\" -ne 0"
			}
			acts = append(acts, a)
		}
		p[i].Actions = acts
	}
	p[2].Actions = append(p[2].Actions,
		installer.Run("sh", "-ec", "schemes=$(doveadm pw -l); echo \"$schemes\"; printf '%s\\n' \"$schemes\" | grep -Fq ARGON2ID"),
		installer.WriteFile("/etc/init.d/mpn-opendkim", alpineDKIMService, 0755),
		installer.Run("rc-update", "-u"),
		installer.Run("sh", "-ec", "for service in mpn-opendkim dovecot postfix; do if rc-service \"$service\" status >/dev/null 2>&1; then rc-service \"$service\" restart; else rc-service \"$service\" start; fi; done"),
		installer.Run("sh", "-ec", "for service in mpn-opendkim dovecot postfix; do rc-update add \"$service\" default; done"),
	)
	return p, nil
}

func AlpineMailOffPlan() installer.Plan {
	return installer.Plan{{Name: "Stop native Alpine mail candidate", Actions: []installer.Action{
		installer.Run("sh", "-c", staleAutoconfigScript(nil)),
		installer.Run("sh", "-ec", "for service in postfix dovecot mpn-opendkim; do if rc-service \"$service\" status >/dev/null 2>&1; then rc-service \"$service\" stop; fi; if rc-update show default | grep -q \"$service\"; then rc-update del \"$service\" default; fi; done"),
	}}}
}

const AlpineMailACMEConf = "/etc/nginx/http.d/05-mpn-mail-acme.conf"

// The certificate is already validated by the ACME client. Use the native
// daemons to reload instead of assuming systemd is present.
func AlpineMailCertificatePlan(chain, key []byte) installer.Plan {
	return installer.Plan{{Name: "Alpine mail certificate", Actions: []installer.Action{
		installer.Run("install", "-d", "-m", "0750", "-o", "root", "-g", "root", CertDir),
		installer.WriteFile(CertFile, string(chain), 0644), installer.WriteFile(KeyFile, string(key), 0600),
		installer.Run("postfix", "check"), installer.Run("postfix", "reload"), installer.Run("doveadm", "reload"),
		installer.Run("sh", "-ec", `for i in $(seq 1 50); do if test -S /run/dovecot/auth-client && rc-service dovecot status >/dev/null 2>&1; then exit 0; fi; sleep 0.2; done; echo "Dovecot authentication socket did not return" >&2; exit 1`),
	}}}
}
