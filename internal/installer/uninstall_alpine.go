package installer

import "fmt"

// Alpine uses OpenRC and APK. No systemd, apt, dnf or host SSH service is
// touched. This plan is for the dedicated Alpine installation made by mpn.
const alpineUninstallServices = `set -eu
stop_one() {
  s=$1
  [ -f "/etc/init.d/$s" ] || return 0
  if rc-service "$s" status >/dev/null 2>&1; then rc-service "$s" stop; fi
  if rc-service "$s" status >/dev/null 2>&1; then echo "still running: $s" >&2; exit 1; fi
  rc-update del "$s" -a >/dev/null 2>&1 || true
}
# Nginx depends on the panel, and the web depends on the root helper.
stop_one nginx
stop_one mpn-web
for f in /etc/init.d/mpn-* /etc/init.d/php*-fpm /etc/init.d/php-fpm*; do
  [ -f "$f" ] || continue
  s=${f##*/}
  [ "$s" = mpn-root ] && continue
  stop_one "$s"
done
for s in mariadb postgresql redis valkey memcached postfix dovecot opendkim named apache2 fail2ban clamd freshclam; do stop_one "$s"; done
stop_one mpn-root
`

// Only explicit APK world entries for panel services. Keep the host SSH,
// OpenRC, firewall utility, certificates and shared runtime libraries.
const alpineUninstallPackages = `set -eu
p=$(sed 's/[<>=~@].*$//' /etc/apk/world | grep -E '^(nginx(-.*)?|php[0-9]+(-.*)?|mariadb(-.*)?|postgresql[0-9]*(-.*)?|redis(-.*)?|valkey(-.*)?|memcached(-.*)?|apache2(-.*)?|postfix(-.*)?|dovecot(-.*)?|opendkim(-.*)?|bind(-.*)?|fail2ban(-.*)?|clamav(-.*)?|sqlite)$' || true)
if [ -n "$p" ]; then apk del $p; fi
`

const alpineUninstallSites = `set -eu
# Only accounts carrying the exact marker installed by mpn are deleted.
getent passwd >/dev/null
users=$(getent passwd | awk -F: '$5 ~ /^mpn site [a-z0-9-]+$/ {print $1}')
for u in $users; do
  home=$(getent passwd "$u" | cut -d: -f6)
  [ "$home" = "/home/$u" ] || { echo "unexpected site home: $u" >&2; exit 1; }
  pkill -KILL -u "$u" 2>/dev/null || true
  userdel -r "$u"
done
`

const alpineUninstallAccounts = `set -eu
# mpn-web on Alpine is created by BusyBox adduser without a GECOS marker.
# The dedicated-install marker and exact panel account/group are required.
if getent passwd mpn-web >/dev/null; then
  [ "$(id -gn mpn-web)" = mpn-web ] || exit 1
  userdel mpn-web
fi
if getent group mpn-site-ssh >/dev/null; then groupdel mpn-site-ssh; fi
`

func AlpineUninstallPlan(mode, backupDir string) (Plan, error) {
	if !ValidUninstallMode(mode) {
		return nil, fmt.Errorf("invalid uninstall mode %q", mode)
	}
	plan := Plan{{Name: "Require a dedicated Alpine Mini Panel installation", Actions: []Action{
		Run("sh", "-ec", "test -f /etc/mpn-alpine-preview && grep -qx installed /etc/mpn-alpine-preview && test -x /usr/local/bin/mpn"),
	}}}
	if mode == UninstallBackup {
		// Reuse precisely the same fail-closed website backup step, including
		// signed manifests, SQLite snapshots and saving the signing key.
		shared, err := UninstallPlan(mode, backupDir, false)
		if err != nil {
			return nil, err
		}
		plan = append(plan, shared[0])
	}
	plan = append(plan,
		Step{Name: "Stop OpenRC services", Actions: []Action{
			Run("sh", "-ec", alpineUninstallServices),
			best("nft delete table inet mpn 2>/dev/null"),
		}},
		Step{Name: "Remove APK server packages", Actions: []Action{
			Run("sh", "-ec", alpineUninstallPackages),
		}},
		Step{Name: "Remove managed website accounts and files", Actions: []Action{
			Run("sh", "-ec", alpineUninstallSites),
			Run("sh", "-ec", alpineUninstallAccounts),
			best(mpnAccountsScript()),
		}},
		Step{Name: "Remove panel files and OpenRC configuration", Actions: []Action{
			Run("sh", "-ec", `rm -f /etc/init.d/mpn-* /etc/periodic/daily/mpn-* /etc/periodic/hourly/mpn-* /etc/periodic/weekly/mpn-* /etc/periodic/monthly/mpn-* /etc/logrotate.d/mpn-* /var/log/mpn-*.log
# Old source-PHP init scripts are not package-owned.
for f in /etc/init.d/php*-fpm /etc/init.d/php-fpm*; do
  [ -f "$f" ] || continue
  if grep -q '/opt/mpn/php/' "$f"; then rm -f "$f"; fi
done
rc-update -u`),
			best(motdRestoreScript),
			Run("rm", "-rf", "/etc/mpn", "/etc/mpn-apache", "/var/lib/mpn", "/var/lib/mpn-web", pmaState, adminerState, "/var/lib/mpn-mail", "/usr/share/mpn", "/usr/local/share/mpn", "/opt/mpn", "/opt/node", "/var/log/mpn", "/var/cache/ngx_pagespeed", "/var/vmail", "/var/backups/mpn",
				"/etc/nginx", "/usr/lib/nginx", "/etc/php", "/etc/mysql", "/etc/my.cnf.d/99-mpn.cnf", "/var/lib/mysql", "/var/lib/postgresql", "/var/lib/redis", "/var/lib/valkey", "/etc/dovecot", "/etc/postfix", "/etc/opendkim", "/etc/opendkim.conf", "/etc/bind/mpn", "/var/cache/bind/mpn", "/etc/ssh/mpn-lab.conf", "/usr/local/libexec/mpn-app-launchers", "/usr/local/libexec/mpn-apache-launchers", "/usr/local/libexec/mpn-cache-launchers", "/run/mpn", "/run/mpn-web", "/run/mpn-app", "/run/mpn-redis", "/run/mpn-memcached", "/run/mpn-backup-locks", "/run/mpn-apache-front", "/run/mpn-apache-php", "/run/mpn-phpbb"),
		}},
		Step{Name: "Remove the panel binaries and installation marker", Actions: []Action{
			Run("rm", "-f", mpnBinary, "/usr/local/bin/mpn.prev", "/usr/local/bin/mpn-cloud", "/usr/local/bin/mpn-mail", "/usr/local/bin/mpn-sqliteadmin", "/etc/mpn-alpine-preview"),
		}},
	)
	return plan, nil
}
