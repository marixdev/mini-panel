package installer

import (
	"fmt"
	"strings"

	"mpn/internal/site"
)

// Alpine uses Valkey for the Redis protocol. No global TCP daemon is enabled.
func AlpineCachePackage(kind string) (pkg, bin string, err error) {
	switch kind {
	case CacheRedis:
		return "valkey", "/usr/bin/valkey-server", nil
	case CacheMemcached:
		return "memcached", "/usr/bin/memcached", nil
	}
	return "", "", fmt.Errorf("unknown cache %q", kind)
}

func AlpineCacheInstallPlan(kind string) (Plan, error) {
	pkg, _, err := AlpineCachePackage(kind)
	if err != nil {
		return nil, err
	}
	return Plan{{Name: "Install " + pkg + " (per-site OpenRC)", Actions: []Action{
		Run("apk", "add", "--no-cache", pkg, "setpriv", "runuser"),
		Run("sh", "-ec", `service=$1
if rc-service --exists "$service" >/dev/null 2>&1; then
  if rc-service "$service" status >/dev/null 2>&1; then rc-service "$service" stop; fi
  if [ -L "/etc/runlevels/default/$service" ]; then rc-update del "$service" default; fi
fi`, "mpn-cache-package", pkg),
	}}}, nil
}

func AlpineCacheService(kind, name string) string { return "mpn-" + kind + "-" + name }

func AlpineCacheOnPlan(kind string, s site.Site, mb int) (Plan, error) {
	_, bin, err := AlpineCachePackage(kind)
	if err != nil {
		return nil, err
	}
	if err := s.Validate(); err != nil {
		return nil, err
	}
	if !site.ValidName(s.User) || site.IsReservedUser(s.User) || strings.HasPrefix(s.User, "mpn-") {
		return nil, fmt.Errorf("invalid cache account")
	}
	if err := ValidCacheMB(mb); err != nil {
		return nil, err
	}
	service := AlpineCacheService(kind, s.Name)
	dir := "/run/mpn-" + kind + "/" + s.Name
	sock := CacheSocket(kind, s.Name)
	launcher := "/usr/local/libexec/mpn-cache-launchers/" + service
	var args string
	if kind == CacheRedis {
		args = fmt.Sprintf("--port 0 --unixsocket %s --unixsocketperm 700 --maxmemory %dmb --maxmemory-policy allkeys-lru --save '' --appendonly no --daemonize no --dir %s --rename-command CONFIG '' --rename-command MODULE '' --rename-command DEBUG '' --rename-command REPLICAOF '' --rename-command SLAVEOF ''", sock, mb, dir)
	} else {
		args = fmt.Sprintf("-s %s -a 0700 -p 0 -U 0 -m %d -t 1 -c 128", sock, mb)
	}
	script := fmt.Sprintf("#!/bin/sh\nset -eu\n[ \"$(id -un)\" = %s ] && [ \"$(id -u)\" -ne 0 ] || exit 1\numask 077\nrm -f -- %s\nexec %s %s\n", s.User, sock, bin, args)
	init := fmt.Sprintf(`#!/sbin/openrc-run
supervisor=supervise-daemon
command=$(PATH=/sbin:/usr/sbin:/bin:/usr/bin command -v setpriv)
command_args="--reuid=%[1]s --regid=%[1]s --init-groups --no-new-privs -- %[2]s"
respawn_delay=3
respawn_max=5
respawn_period=60
start_pre() {
    [ "$(id -u %[1]s)" -ne 0 ] || return 1
    install -d -o root -g root -m 0755 /run/mpn-%[3]s || return 1
    [ ! -L %[4]s ] || return 1
    install -d -o %[1]s -g %[1]s -m 0700 %[4]s || return 1
}
`, s.User, launcher, kind, dir)
	return Plan{{Name: "OpenRC " + kind + " for " + s.Name, Actions: []Action{
		Run("test", "-x", bin),
		Run("install", "-d", "-o", "root", "-g", "root", "-m", "0755", "/usr/local/libexec/mpn-cache-launchers"),
		WriteFile(launcher, script, 0755),
		WriteFile("/etc/init.d/"+service, init, 0755),
		Run("rc-service", service, "restart"),
		Run("sh", "-ec", `for i in $(seq 1 15); do
  if rc-service "$1" status >/dev/null 2>&1 && runuser -u "$2" -- test -S "$3"; then exit 0; fi
  sleep 1
done
rc-service "$1" stop || true
echo "cache socket not ready" >&2
exit 1`, "mpn-cache-ready", service, s.User, sock),
		Run("rc-update", "add", service, "default"),
	}}}, nil
}

func AlpineCacheOffPlan(kind, name string) (Plan, error) {
	if !ValidCacheKind(kind) || !site.ValidName(name) {
		return nil, fmt.Errorf("invalid cache identity")
	}
	service := AlpineCacheService(kind, name)
	return Plan{{Name: "Stop " + service, Actions: []Action{
		Run("sh", "-ec", `service=$1
if [ -f "/etc/init.d/$service" ]; then
  if rc-service "$service" status >/dev/null 2>&1; then rc-service "$service" stop; fi
  if [ -L "/etc/runlevels/default/$service" ]; then rc-update del "$service" default; fi
  rm -f -- "/etc/init.d/$service"
fi`, "mpn-cache-off", service),
		Run("rm", "-f", "/usr/local/libexec/mpn-cache-launchers/"+service),
		Run("rm", "-rf", "/run/mpn-"+kind+"/"+name),
	}}}, nil
}

func AlpineCacheRemovePlan(kind string, users []string) (Plan, error) {
	pkg, _, err := AlpineCachePackage(kind)
	if err != nil {
		return nil, err
	}
	if len(users) != 0 {
		return nil, fmt.Errorf("%s still used by %s", kind, strings.Join(users, ", "))
	}
	return Plan{{Name: "Remove " + pkg, Actions: []Action{Run("sh", "-ec", `for f in /etc/init.d/mpn-"$1"-*; do
  [ ! -e "$f" ] || { echo "Existing per-site cache service" >&2; exit 1; }
done`, "mpn-cache-remove", kind), Run("apk", "del", pkg)}}}, nil
}
