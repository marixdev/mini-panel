package installer

import (
	"fmt"
	"regexp"
	"strings"
)

// The removal of Mini Panel from a machine, with everything it installed and every website on it: "mpn uninstall". Two modes:
//
//   - UninstallAll deletes it all: websites, their files and databases, the programs (nginx, PHP, MariaDB or MySQL, PostgreSQL,
//     Redis, Memcached, the mail servers), their data, the backups on this machine and the panel itself.
//   - UninstallBackup backs every website up first (files and databases, as the nightly backup does) and moves the backups, with the
//     key that signs them, to /root/mpn-backups-<time> before deleting the rest. A backup that fails stops the uninstall before
//     anything is deleted.
//
// What is kept in both modes: the SSH settings (a port chosen on the Security page stays, so the next login works as the last one),
// the swap file, the repositories of EPEL and Remi on the RHEL family, and the copies in off-site storage.
//
// The steps after the backup are best effort: a part that is already gone, or fails, does not stop the rest, so that a machine is
// not left half removed with the panel that could finish the job already deleted.

const (
	UninstallAll    = "all"
	UninstallBackup = "backup"
	// UninstallLog is where the uninstall writes what it did; the panel is gone by the time anybody reads it.
	UninstallLog = "/root/mpn-uninstall.log"
)

// ValidUninstallMode reports whether m is one of the two modes.
func ValidUninstallMode(m string) bool { return m == UninstallAll || m == UninstallBackup }

var backupDirRe = regexp.MustCompile(`^/root/mpn-backups-[0-9]{8}-[0-9]{6}$`)

// best runs a script and ignores its failure.
func best(script string) Action { return Run("sh", "-c", "{ "+script+"\n} || true") }

// debPackageRe and elPackageRe pick, out of the installed packages, the ones mpn installs. Nothing else on the machine is matched:
// the names are anchored and the libraries the system itself needs are not in them.
const (
	debPackageRe = `^(nginx|nginx-module-.*|mod-pagespeed.*|php-common|php[0-9.]+(-.*)?|mariadb-server.*|mariadb-client.*|mariadb-common|mysql-server.*|mysql-client.*|mysql-community-.*|mysql-common|postgresql-[0-9]+|postgresql-client-[0-9]+|postgresql-common|postgresql-client-common|redis-server|redis-tools|valkey.*|memcached|postfix|dovecot-.*|opendkim|opendkim-tools|fail2ban|libnginx-mod-.*|modsecurity-crs)$`
	elPackageRe  = `^(nginx|nginx-module-.*|php[0-9]+-.*|MariaDB-.*|mariadb-server.*|mysql-community-.*|postgresql[0-9]+(-.*)?|redis|valkey.*|memcached|postfix|dovecot|opendkim|opendkim-tools|fail2ban.*)$`
)

// uninstallPackagesScript removes the packages, with their settings on Debian and Ubuntu (purge). nginx is held against upgrades
// first, and the hold would keep it.
func uninstallPackagesScript(el bool) string {
	if el {
		return `dnf -q versionlock delete nginx >/dev/null 2>&1 || true
p=$(rpm -qa --qf '%{NAME}\n' | grep -E '` + elPackageRe + `' | sort -u | tr '\n' ' ')
[ -z "$p" ] || dnf -y -q remove $p`
	}
	return `apt-mark unhold nginx >/dev/null 2>&1 || true
p=$(dpkg-query -W -f='${db:Status-Abbrev} ${Package}\n' 2>/dev/null | awk '$1 ~ /^[hi]i/ {print $2}' | grep -E '` + debPackageRe + `' | sort -u | tr '\n' ' ')
[ -z "$p" ] || DEBIAN_FRONTEND=noninteractive apt-get -o DPkg::Lock::Timeout=300 purge -y $p
DEBIAN_FRONTEND=noninteractive apt-get -o DPkg::Lock::Timeout=300 autoremove -y --purge >/dev/null 2>&1 || true`
}

// siteAccountsScript deletes every account mpn made for a website (its comment is "mpn site <name>"), with its home folder,
// which holds the files of the website. An account mpn did not make is never touched.
const siteAccountsScript = `getent passwd | awk -F: '$5 ~ /^mpn site [a-z0-9-]+$/ {print $1}' | while read -r u; do
  loginctl terminate-user "$u" >/dev/null 2>&1 || true
  pkill -KILL -u "$u" 2>/dev/null || true
  sleep 0.3
  userdel -r "$u" 2>/dev/null || userdel "$u" || true
  echo "deleted the account $u and its files"
done`

// mpnAccountsScript deletes the accounts of the panel itself, each only when it carries the mark mpn gave it.
func mpnAccountsScript() string {
	var b strings.Builder
	for _, a := range []struct{ user, mark string }{{"mpn-web", webMark}, {pmaAccount, pmaMark}, {adminerAccount, adminerMark},
		{FleetAgentUser, FleetAgentMark}, {FleetHubUser, FleetHubMark}} {
		fmt.Fprintf(&b, "if [ \"$(getent passwd %[1]s | cut -d: -f5)\" = '%[2]s' ]; then userdel %[1]s; fi\n", a.user, a.mark)
	}
	// The web mail and the mail store have no mark; they are known by their home folders, which only mpn uses.
	b.WriteString(`[ "$(getent passwd mpn-mail | cut -d: -f6)" = /nonexistent ] && userdel mpn-mail
[ "$(getent passwd vmail | cut -d: -f6)" = /var/vmail ] && userdel vmail
for g in mpn-web mpn-pma mpn-adminer mpn-mail vmail ` + FrontGroup + ` ` + FleetAgentUser + ` ` + FleetHubUser + ` ` + CtlGroup + `; do getent group "$g" >/dev/null && groupdel "$g" 2>/dev/null; done
true`)
	return b.String()
}

// unitsScript stops, disables and deletes the units of mpn and of the websites (app-<site>.service, their background services,
// the Redis and Memcached of each website). The running uninstall is a transient unit, not a file in /etc/systemd/system, so it is
// not among them.
const unitsScript = `cd /etc/systemd/system || exit 0
for f in mpn-*.timer mpn-*.socket mpn-*.service mpn-*.slice app-*.service; do
  [ -e "$f" ] || continue
  systemctl disable --now "$f" >/dev/null 2>&1 || systemctl stop "$f" >/dev/null 2>&1 || true
done
for f in mpn-*.timer mpn-*.socket mpn-*.service mpn-*.slice app-*.service; do [ -e "$f" ] && rm -f "$f"; done
rm -rf mpn-web.service.d mpn-web.socket.d mpn-backup.service.d
systemctl daemon-reload
systemctl stop mpn-bg.slice mpn.slice >/dev/null 2>&1 || true
systemctl reset-failed >/dev/null 2>&1 || true`

// motdRestoreScript gives the login message back what the panel turned off.
const motdRestoreScript = `rm -f ` + motdFile + `
if [ -d /etc/mpn/motd-off ]; then for f in /etc/mpn/motd-off/*; do [ -e "$f" ] && mv "$f" /etc/update-motd.d/; done; fi
for f in /etc/update-motd.d/*; do [ -f "$f" ] && chmod +x "$f"; done
[ -e /etc/motd.mpn-orig ] && mv /etc/motd.mpn-orig /etc/motd
true`

// filesOfMpn are the folders and files mpn writes, beside those of the packages it removes.
var filesOfMpn = []string{
	"/etc/mpn", "/etc/mpn-apache", "/var/lib/mpn", "/var/lib/mpn-web", pmaState, adminerState, "/var/lib/mpn-mail",
	"/usr/share/mpn", "/usr/local/share/mpn", "/opt/node", "/opt/mpn", "/var/log/mpn", "/var/cache/ngx_pagespeed", "/var/vmail",
	PanelTunnelConf, "/etc/systemd/journald.conf.d/mpn.conf", "/etc/ssh/sshd_config.d/10-mpn-panel.conf",
	// What the programs leave behind after they are removed: settings, and the data of the database servers.
	"/etc/nginx", "/usr/lib/nginx", "/etc/php", "/var/lib/php", "/etc/mysql", "/var/lib/mysql", "/etc/my.cnf.d/99-mpn.cnf", "/etc/postgresql",
	"/var/lib/postgresql", "/var/lib/pgsql", "/var/lib/redis", "/var/lib/valkey", "/etc/redis", "/etc/valkey", "/etc/dovecot",
	"/etc/postfix", "/etc/opendkim", "/etc/opendkim.conf", "/var/spool/postfix/opendkim", "/etc/fail2ban/jail.d/mpn.conf",
	"/etc/fail2ban/filter.d/mpn-panel.conf", "/etc/fail2ban/filter.d/mpn-modsec.conf", "/run/mpn-web", "/run/mpn-app",
	"/run/mpn-redis", "/run/mpn-memcached",
	// The repositories mpn added, and their keys.
	"/etc/apt/sources.list.d/nginx.list", "/etc/apt/sources.list.d/modpagespeed.list", "/etc/apt/sources.list.d/sury-php.sources",
	"/etc/apt/sources.list.d/mariadb.sources", "/etc/apt/sources.list.d/mysql.sources", "/etc/apt/sources.list.d/pgdg.sources",
	"/etc/apt/preferences.d/99-mpn-nginx", "/usr/share/keyrings/nginx-archive-keyring.gpg", "/usr/share/keyrings/sury-php.gpg",
	"/usr/share/keyrings/mariadb.asc", "/usr/share/keyrings/mysql.asc", "/usr/share/keyrings/pgdg.asc",
	"/usr/share/keyrings/modpagespeed-archive-keyring.gpg", "/etc/yum.repos.d/nginx.repo", "/etc/yum.repos.d/mariadb.repo",
	"/etc/yum.repos.d/mysql-community.repo",
}

// UninstallPlan is the removal in mode, on the RHEL family when el is set. backupDir is where the backups go in UninstallBackup
// (/root/mpn-backups-<time>); it is ignored in UninstallAll.
func UninstallPlan(mode, backupDir string, el bool) (Plan, error) {
	if !ValidUninstallMode(mode) {
		return nil, fmt.Errorf("the mode must be %q or %q", UninstallAll, UninstallBackup)
	}
	var plan Plan
	if mode == UninstallBackup {
		if !backupDirRe.MatchString(backupDir) {
			return nil, fmt.Errorf("invalid backup folder %q", backupDir)
		}
		// Not best effort: without the backups nothing may be deleted.
		plan = append(plan, Step{Name: "back up every website", Actions: []Action{
			Run(mpnBinary, "backup", "create", "-all", "-apply"),
			Run("sh", "-c", `set -e
[ ! -e '`+backupDir+`' ] || { echo '`+backupDir+` exists already' >&2; exit 1; }
install -d -m 0700 /root
if [ -d /var/backups/mpn ]; then mv /var/backups/mpn '`+backupDir+`'; else install -d -m 0700 '`+backupDir+`'; fi
chmod 0700 '`+backupDir+`'
[ ! -s /etc/mpn/backup.key ] || install -m 0600 /etc/mpn/backup.key '`+backupDir+`/backup.key'
echo "the backups are in `+backupDir+`"`),
		}})
	}
	files := append([]string{}, filesOfMpn...)
	files = append(files, "/var/backups/mpn")
	plan = append(plan,
		Step{Name: "stop the panel, the websites and their services", Actions: []Action{
			best(unitsScript),
			best("nft delete table inet mpn 2>/dev/null"),
			best("rm -f /etc/cron.d/mpn-* /etc/logrotate.d/mpn-* /etc/tmpfiles.d/mpn-*"),
		}},
		Step{Name: "delete the websites", Actions: []Action{best(siteAccountsScript)}},
		Step{Name: "remove the programs", Actions: []Action{
			best("systemctl stop nginx 'php*-fpm' mariadb mysql mysqld 'postgresql*' redis-server valkey memcached postfix dovecot opendkim fail2ban >/dev/null 2>&1"),
			best(uninstallPackagesScript(el)),
		}},
		Step{Name: "delete the files of mpn", Actions: []Action{
			best("rm -f /etc/yum.repos.d/pgdg*.repo"),
			best("command -v semodule >/dev/null && semodule -l | grep -qx mpn_panel && semodule -r mpn_panel"),
			Run(append([]string{"rm", "-rf"}, files...)...),
			best(motdRestoreScript),
			best("sshd -t 2>/dev/null && { systemctl reload ssh 2>/dev/null || systemctl reload sshd; }"),
			best(mpnAccountsScript()),
		}},
		// Last: the program that runs this plan.
		Step{Name: "remove the program", Actions: []Action{
			Run("rm", "-f", mpnBinary, "/usr/local/bin/mpn-cloud", "/usr/local/bin/mpn-mail"),
		}},
	)
	return plan, nil
}
