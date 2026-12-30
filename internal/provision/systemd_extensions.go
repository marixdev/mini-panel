package provision

import (
	"fmt"
	"maps"
	"slices"

	"mpn/internal/distro"
	"mpn/internal/installer"
	"mpn/internal/site"
)

// Debian/Ubuntu and EL use a private systemd PHP-FPM unit only for divergent
// startup configuration. The nginx socket is under the existing /run/php.
func systemdProfileStep(s site.Site, o Options) installer.Step {
	name, dir, socket := s.PHPProfileName(), s.PHPProfileDir(), s.NginxPHPSocket()
	bin := distro.PHPFPMBinary(s.PHPVersion)
	prepare := []string{MkrootBinary, "site", "php-profile-prepare", "-name", s.Name, "-php", s.PHPVersion}
	for _, id := range slices.Sorted(maps.Keys(s.PHPExtensions)) {
		prepare = append(prepare, "-extension", fmt.Sprintf("%s=%t", id, s.PHPExtensions[id]))
	}
	conf := "[global]\nerror_log = /var/log/mpn/sites/" + s.Name + "/php-profile-error.log\ndaemonize = no\n\n" + PHPPool(s, o)
	unit := fmt.Sprintf(`[Unit]
Description=Mini Panel isolated website PHP-FPM
After=local-fs.target systemd-tmpfiles-setup.service
Before=nginx.service
[Service]
Type=simple
Environment=PHP_INI_SCAN_DIR=%s/conf.d
ExecStartPre=/usr/bin/install -d -o root -g root -m 0755 /run/php
ExecStartPre=%s -t -y %s/fpm.conf
ExecStart=%s -F -y %s/fpm.conf
ExecReload=/bin/kill -USR2 $MAINPID
KillSignal=SIGQUIT
Restart=on-failure
[Install]
WantedBy=multi-user.target
`, dir, bin, dir, bin, dir)
	actions := []installer.Action{
		installer.Run(prepare...),
		installer.WriteFile(dir+"/fpm.conf", conf, 0600),
		installer.WriteFile("/etc/systemd/system/"+name+".service", unit, 0644),
		installer.Run("install", "-d", "-o", "root", "-g", "root", "-m", "0755", "/run/php"),
	}
	if distro.IsEL() {
		actions = append(actions, installer.PHPProfileSELinux(dir))
		if s.PHPExtensions["ioncube"] {
			// Root CLI probes do not establish that the SELinux-confined
			// FPM process can load the vendor library. Run the actual FPM
			// binary through systemd before switching the site's nginx
			// configuration. PHP otherwise exits zero on loader failure.
			actions = append(actions, installer.Run("sh", "-ec", `out=$(systemd-run --quiet --wait --pipe --collect --setenv="PHP_INI_SCAN_DIR=$1/conf.d" "$2" -m 2>&1) || { printf '%s\n' "$out" >&2; exit 1; }
printf '%s\n' "$out"
printf '%s\n' "$out" | grep -Eiq '^(the )?ioncube (php )?loader( \+ ioncube24)?$' || {
  echo "ionCube cannot load in the systemd PHP-FPM context; the website has not switched runtimes" >&2
  exit 1
}
`, "mpn-ioncube-fpm-probe", dir, bin))
		}
	}
	actions = append(actions,
		installer.Run("sh", "-ec", `PHP_INI_SCAN_DIR="$1/conf.d" "$2" -t -y "$1/fpm.conf" >/dev/null 2>&1`, "mpn-profile-test", dir, bin),
		installer.Run("systemctl", "daemon-reload"),
		installer.Run("systemctl", "restart", name+".service"),
		installer.Run("sh", "-ec", `for i in $(seq 1 15); do
  if test -S "$1" && systemctl is-active --quiet "$2"; then exit 0; fi
  sleep 1
done
echo "isolated PHP-FPM socket did not become ready" >&2
exit 1`, "mpn-profile-ready", socket, name+".service"),
		installer.Run("systemctl", "enable", name+".service"),
	)
	return installer.Step{Name: "Isolated PHP " + s.PHPVersion + " extension profile", Actions: actions}
}
func systemdDropProfileActions(s site.Site) []installer.Action {
	return []installer.Action{
		installer.Run("sh", "-ec", `name=$1
unit="$name.service"
if systemctl is-active --quiet "$unit"; then systemctl stop "$unit"; fi
if [ -f "/etc/systemd/system/$unit" ]; then systemctl disable "$unit"; fi
rm -f -- "/etc/systemd/system/$unit" "/etc/systemd/system/multi-user.target.wants/$unit" "/run/php/$name.sock"
systemctl daemon-reload
rm -rf -- "/etc/mpn/php-profiles/$name"`, "mpn-drop-profile", s.PHPProfileName()),
	}
}
