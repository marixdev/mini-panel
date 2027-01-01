package provision

import (
	"fmt"
	"mpn/internal/apache"
	"mpn/internal/installer"
	"mpn/internal/site"
)

func AlpineApacheService(s site.Site) string { return "mpn-apache-" + s.Name }

func alpineApacheLauncher(s site.Site) string {
	return "/usr/local/libexec/mpn-apache-launchers/" + s.Name
}

// The namespace is created before either daemon starts. The parent OpenRC
// process supervises unshare; termination of the private PID namespace also
// terminates Apache workers and all front proxy children. Never fall back to
// a host-network listener if the kernel denies a namespace or mount.
func alpineApacheScript(s site.Site) string {
	return fmt.Sprintf(`#!/bin/sh
set -eu
test "$(id -u)" = 0
test "$(id -u %[1]s)" -ne 0
test -d /home/%[1]s
test ! -L /home/%[1]s
ip link set lo up
mount --bind /home/%[1]s /run/mpn-apache-%[2]s/home
mount -t tmpfs -o mode=0755,nosuid,nodev,noexec tmpfs /home
mkdir /home/%[1]s
mount --bind /run/mpn-apache-%[2]s/home /home/%[1]s
mount -o remount,bind,ro,nosuid,nodev /home/%[1]s
mount -t tmpfs -o mode=1777,nosuid,nodev,noexec tmpfs /tmp
ulimit -n 1024
# Only the administrator owns the front socket directory. The listener
# forks a child with nginx credentials before opening the backend connection.
rm -f -- %[3]s
setpriv --reuid=%[1]s --regid=%[1]s --clear-groups --no-new-privs -- /usr/sbin/httpd -t -f %[4]s
setpriv --reuid=%[1]s --regid=%[1]s --clear-groups --no-new-privs -- /usr/sbin/httpd -f %[4]s -DFOREGROUND &
a=$!
setpriv --no-new-privs -- socat -T 90 UNIX-LISTEN:%[3]s,fork,max-children=16,mode=0660,user=root,group=nginx,su=nginx TCP:127.0.0.1:8081 &
p=$!
trap 'kill "$a" "$p" 2>/dev/null || true; exit 0' TERM INT
while kill -0 "$a" 2>/dev/null && kill -0 "$p" 2>/dev/null; do sleep 1; done
kill "$a" "$p" 2>/dev/null || true
exit 1
`, s.User, s.Name, site.ApacheSocket(s.Name), apache.ConfigPath(s))
}

func alpineApacheInit(s site.Site) string {
	return fmt.Sprintf(`#!/sbin/openrc-run
supervisor=supervise-daemon
command=$(PATH=/sbin:/usr/sbin:/bin:/usr/bin command -v unshare)
command_args="--mount --net --pid --fork --kill-child --mount-proc --propagation private %[1]s"
respawn_delay=3
respawn_max=5
respawn_period=60
output_log=/var/log/mpn-apache-%[2]s.log
error_log=/var/log/mpn-apache-%[2]s.log
depend() { need net; after %[4]s; }
start_pre() {
    install -d -o root -g root -m 0755 /run/mpn-apache-front /run/mpn-apache-%[2]s /run/mpn-apache-%[2]s/home || return 1
    install -d -o %[3]s -g %[3]s -m 0700 /run/mpn-apache-%[2]s/runtime || return 1
}
`, alpineApacheLauncher(s), s.Name, s.User, "nginx")
}

func alpineApacheStep(s site.Site, o Options) (installer.Step, error) {
	if o.Profile.Resource.Limited() {
		return installer.Step{}, fmt.Errorf("Apache hybrid requires the full memory profile")
	}
	conf, err := apache.AlpineConfig(s, AlpinePHPSocket(s))
	if err != nil {
		return installer.Step{}, err
	}
	service := AlpineApacheService(s)
	return installer.Step{Name: "Isolated Alpine Apache", Actions: []installer.Action{
		installer.Run("apk", "add", "--no-cache", "apache2", "apache2-proxy", "mailcap", "socat", "util-linux", "setpriv", "iproute2"),
		installer.Run("install", "-d", "-o", "root", "-g", "root", "-m", "0755", "/etc/mpn-apache", "/usr/local/libexec/mpn-apache-launchers"),
		installer.WriteFile(apache.ConfigPath(s), conf, 0644),
		installer.WriteFile(alpineApacheLauncher(s), alpineApacheScript(s), 0755),
		installer.WriteFile("/etc/init.d/"+service, alpineApacheInit(s), 0755),
		installer.Run("rc-service", service, "restart"),
		installer.Run("sh", "-ec", `for i in $(seq 1 20); do
  if rc-service "$1" status >/dev/null 2>&1 && code=$(curl --noproxy '*' --silent --max-time 2 --unix-socket "$2" -H "Host: $3" -o /dev/null -w '%{http_code}' http://localhost/__mpn_apache_health); then
    if [ "$code" = 204 ] && [ -S "$2" ] && [ "$(stat -c '%u:%G:%a' "$2" 2>/dev/null || true)" = '0:nginx:660' ]; then
      exit 0
    fi
  fi
  sleep 1
done
rc-service "$1" stop >&2 || true
echo "isolated Apache did not become ready" >&2
exit 1`, "mpn-apache-ready", service, site.ApacheSocket(s.Name), s.Primary()),
		installer.Run("rc-update", "add", service, "default"),
	}}, nil
}

func alpineDropApacheStep(s site.Site) installer.Step {
	return installer.Step{Name: "Remove Alpine Apache", Actions: []installer.Action{
		installer.Run("sh", "-ec", `service=$1
if [ -f "/etc/init.d/$service" ]; then
  if rc-service "$service" status >/dev/null 2>&1; then rc-service "$service" stop; fi
  if [ -L "/etc/runlevels/default/$service" ]; then rc-update del "$service" default; fi
  rm -f -- "/etc/init.d/$service"
fi`, "mpn-apache-remove", AlpineApacheService(s)),
		installer.Run("rm", "-f", apache.ConfigPath(s), alpineApacheLauncher(s), site.ApacheSocket(s.Name)),
		installer.Run("rm", "-rf", "/run/mpn-apache-"+s.Name),
	}}
}
