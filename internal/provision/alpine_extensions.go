package provision

import (
	"fmt"
	"maps"
	"slices"
	"strings"

	"mpn/internal/distro"
	"mpn/internal/installer"
	"mpn/internal/site"
)

// The independent master is only created when a website diverges from the
// shared runtime. All filenames and arguments derive from validated IDs.
func alpineProfileStep(s site.Site, o Options) installer.Step {
	name, dir, socket := s.PHPProfileName(), s.PHPProfileDir(), s.PHPProfileSocket()
	bin := distro.Alpine.PHPFPMBinary(s.PHPVersion)
	prepare := []string{MkrootBinary, "site", "php-profile-prepare", "-name", s.Name, "-php", s.PHPVersion}
	for _, id := range slices.Sorted(maps.Keys(s.PHPExtensions)) {
		prepare = append(prepare, "-extension", fmt.Sprintf("%s=%t", id, s.PHPExtensions[id]))
	}
	conf := "[global]\nerror_log = /var/log/mpn/sites/" + s.Name + "/php-profile-error.log\ndaemonize = no\n\n" + AlpinePool(s, o)
	service := fmt.Sprintf(`#!/sbin/openrc-run
description="Mini Panel isolated site PHP-FPM"
command="%s"
command_args="-F -y %s/fpm.conf"
command_background=true
pidfile="/run/mpn-php-sites/%s.pid"
export PHP_INI_SCAN_DIR="%s/conf.d"
depend() { after localmount; before nginx; }
start_pre() {
    checkpath --directory --mode 0755 --owner root:root /run/mpn-php-sites || return 1
    "$command" -t -y "%s/fpm.conf" >/dev/null 2>&1
}
`, bin, dir, name, dir, dir)
	return installer.Step{Name: "Isolated PHP " + s.PHPVersion + " extension profile", Actions: []installer.Action{
		installer.Run(prepare...),
		installer.WriteFile(dir+"/fpm.conf", conf, 0600),
		installer.WriteFile("/etc/init.d/"+name, service, 0755),
		installer.Run("install", "-d", "-o", "root", "-g", "root", "-m", "0755", "/run/mpn-php-sites"),
		installer.Run("sh", "-ec", `PHP_INI_SCAN_DIR="$1/conf.d" "$2" -t -y "$1/fpm.conf" >/dev/null 2>&1`, "mpn-profile-test", dir, bin),
		installer.Run("rc-service", name, "restart"),
		installer.Run("sh", "-ec", `for i in $(seq 1 15); do
  if test -S "$1" && rc-service "$2" status >/dev/null 2>&1; then exit 0; fi
  sleep 1
done
echo "isolated PHP-FPM socket did not become ready" >&2
exit 1`, "mpn-profile-ready", socket, name),
		installer.Run("rc-update", "add", name, "default"),
	}}
}

func alpineDropProfileStep(s site.Site) installer.Step {
	name := s.PHPProfileName()
	return installer.Step{Name: "Retire isolated PHP extension profile", Actions: []installer.Action{
		installer.Run("sh", "-ec", `name=$1
bin=$2
if [ -f "/etc/init.d/$name" ]; then
  if rc-service "$name" status >/dev/null 2>&1; then rc-service "$name" stop; fi
  if [ -L "/etc/runlevels/default/$name" ]; then rc-update del "$name" default; fi
  rm -f -- "/etc/init.d/$name"
fi
# Executor rollback can remove a newly written init script after the
# master has started. Stop that exact root-owned service by its pidfile.
pidfile="/run/mpn-php-sites/$name.pid"
if [ -f "$pidfile" ]; then
  pid="$(cat "$pidfile")"
  case "$pid" in ''|*[!0-9]*) exit 1;; esac
  if kill -0 "$pid" 2>/dev/null; then
    case "$(tr '\000' ' ' < "/proc/$pid/cmdline")" in
      *"/etc/mpn/php-profiles/$name/fpm.conf"*) ;;
      *) echo "refusing unrelated PHP process" >&2; exit 1;;
    esac
    start-stop-daemon --stop --pidfile "$pidfile" --exec "$bin" --retry TERM/5/KILL/5
  fi
fi
if [ -L "/etc/runlevels/default/$name" ]; then rm -f -- "/etc/runlevels/default/$name"; fi
rm -f -- "/run/mpn-php-sites/$name.sock" "/run/mpn-php-sites/$name.pid"
rm -rf -- "/etc/mpn/php-profiles/$name"`, "mpn-profile-retire", name, distro.Alpine.PHPFPMBinary(s.PHPVersion)),
	}}
}

// alpinePHPIdentity distinguishes shared pools from independent masters.
func alpinePHPIdentity(s site.Site) string {
	if id := s.PHPProfileName(); id != "" {
		return id
	}
	return "shared-" + strings.ReplaceAll(s.PHPVersion, ".", "")
}
