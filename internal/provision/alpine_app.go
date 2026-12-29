package provision

import (
	"fmt"

	"mpn/internal/installer"
	"mpn/internal/site"
)

// AlpineAppService is a root-managed OpenRC service name, not an arbitrary init path.
func AlpineAppService(s site.Site) string { return "mpn-app-" + s.Name }
func alpineAppLauncher(s site.Site) string { return "/usr/local/libexec/mpn-app-launchers/" + s.Name }

func alpineAppScript(s site.Site, o Options) string {
	port := fmt.Sprint(s.NodePort)
	setup := "umask 077\n"
	if s.UsesSocket() {
		port = site.AppSocket(s.Name)
		setup = "umask 007\nexport SOCKET=" + port + "\nrm -f -- \"$SOCKET\"\n"
	}
	command := s.Root + "/" + s.Entry
	mem := o.Profile.RuntimeMemoryDefault(o.NodeMemMB)
	switch s.Kind {
	case site.Node:
		setup += "export NODE_ENV=production\n"
		if mem > 0 { setup += fmt.Sprintf("export NODE_OPTIONS=--max-old-space-size=%d\n", mem) }
		command = "/usr/bin/node ./" + s.Entry
	case site.Python:
		setup += "export PYTHONUNBUFFERED=1\n"
		entry := s.Entry
		if entry[0] != '-' { entry = "./" + entry }
		command = site.VenvDir(s.User) + "/bin/python " + entry
	case site.Go:
		if mem > 0 { setup += fmt.Sprintf("export GOMEMLIMIT=%dMiB\n", mem) }
	}
	return "#!/bin/sh\nset -eu\n[ \"$(id -un)\" = " + s.User + " ] && [ \"$(id -u)\" -ne 0 ] || exit 1\nexport HOME=/home/" + s.User + "\nexport HOST=127.0.0.1 PORT=" + port + "\ncd " + s.Root + "\n" + setup + "grep -Eq '^NoNewPrivs:[[:space:]]+1 + "\n"
}

func alpineAppInit(s site.Site) string {
	start := ""
	if s.UsesSocket() {
		start = fmt.Sprintf("    install -d -o root -g root -m 0755 /run/mpn-app || return 1\n    install -d -o %s -g nginx -m 2750 %s || return 1\n", s.User, site.AppSocketDir(s.Name))
	}
	return fmt.Sprintf("#!/sbin/openrc-run\nsupervisor=supervise-daemon\ncommand=$(PATH=/sbin:/usr/sbin:/bin:/usr/bin command -v setpriv)\ncommand_args=\"--reuid=%s --regid=%s --init-groups --no-new-privs -- %s\"\noutput_log=/var/log/mpn-app-%s.log\nerror_log=/var/log/mpn-app-%s.log\nrespawn_delay=3\nrespawn_max=5\nrespawn_period=60\ndepend() { need net; }\nstart_pre() {\n%s    return 0\n}\n", s.User, s.User, alpineAppLauncher(s), s.Name, s.Name, start)
}

func alpineAppStep(s site.Site, o Options, requireReady bool) installer.Step {
	service := AlpineAppService(s)
	a := []installer.Action{
		installer.Run("sh", "-ec", "apk info -e setpriv >/dev/null || apk add --no-cache setpriv; PATH=/sbin:/usr/sbin:/bin:/usr/bin setpriv --version"),
		installer.Run("install", "-d", "-m", "0755", "-o", "root", "-g", "root", "/usr/local/libexec/mpn-app-launchers"),
	}
	switch s.Kind {
	case site.Node:
		a = append(a, installer.Run("sh", "-ec", `v=$(node --version); case "$v" in "v$1."*) ;; *) echo "Requested Node.js major is not installed" >&2; exit 1;; esac`, "mpn-node-version", s.NodeVersion))
	case site.Python:
		a = append(a, installer.Run("sh", "-ec", venvScript(s)))
	}
	a = append(a, installer.WriteFile(alpineAppLauncher(s), alpineAppScript(s, o), 0755),
		installer.WriteFile("/etc/init.d/"+service, alpineAppInit(s), 0755))
	// Go starts only after the website owner has uploaded an executable.
	if s.Kind == site.Go && !requireReady {
		a = append(a, installer.Run("sh", "-ec", `if runuser -u "$1" -- test -x "$2"; then rc-update add "$3" default; rc-service "$3" restart; else
if rc-service "$3" status >/dev/null 2>&1; then rc-service "$3" stop; fi
fi`, "mpn-go-start", s.User, s.Root+"/"+s.Entry, service))
	} else {
		a = append(a, installer.Run("rc-update", "add", service, "default"), installer.Run("rc-service", service, "restart"))
	}
	if requireReady || s.Kind != site.Go {
		args := []string{"curl", "--noproxy", "*", "--silent", "--show-error", "--output", "/dev/null", "--max-time", "2", "--write-out", "%{http_code}"}
		if s.UsesSocket() { args = append(args, "--unix-socket", site.AppSocket(s.Name), "http://localhost/") } else { args = append(args, fmt.Sprintf("http://127.0.0.1:%d/", s.NodePort)) }
		check := []string{"sh", "-ec", `service=$1; shift
for i in $(seq 1 15); do
  if rc-service "$service" status >/dev/null 2>&1 && code=$("$@"); then
    case "$code" in [234][0-9][0-9]) exit 0;; esac
  fi
  sleep 1
done
rc-service "$service" stop >&2 || true
rc-update del "$service" default >&2 || true
echo "Application did not answer HTTP requests" >&2
exit 1`, "mpn-app-ready", service}
		a = append(a, installer.Run(append(check, args...)...))
	}
	return installer.Step{Name: "Alpine application service", Actions: a}
}

func alpineDropAppStep(s site.Site) installer.Step {
	return installer.Step{Name: "Remove Alpine application service", Actions: []installer.Action{
		installer.Run("sh", "-ec", `service=$1
if [ -f "/etc/init.d/$service" ]; then
  if rc-service "$service" status >/dev/null 2>&1; then rc-service "$service" stop; fi
  if [ -L "/etc/runlevels/default/$service" ]; then rc-update del "$service" default; fi
  rm -f -- "/etc/init.d/$service"
fi`, "mpn-remove-app", AlpineAppService(s)),
		installer.Run("rm", "-f", alpineAppLauncher(s), "/var/log/mpn-app-"+s.Name+".log"),
		installer.Run("rm", "-rf", site.AppSocketDir(s.Name)),
	}}
}
 /proc/self/status || exit 1\nexec " + command + "\n"
}

func alpineAppInit(s site.Site) string {
	start := ""
	if s.UsesSocket() {
		start = fmt.Sprintf("    install -d -o root -g root -m 0755 /run/mpn-app || return 1\n    install -d -o %s -g nginx -m 2750 %s || return 1\n", s.User, site.AppSocketDir(s.Name))
	}
	return fmt.Sprintf("#!/sbin/openrc-run\nsupervisor=supervise-daemon\ncommand=/usr/bin/setpriv\ncommand_args=\"--reuid=%s --regid=%s --init-groups --no-new-privs -- %s\"\noutput_log=/var/log/mpn-app-%s.log\nerror_log=/var/log/mpn-app-%s.log\nrespawn_delay=3\nrespawn_max=5\nrespawn_period=60\ndepend() { need net; }\nstart_pre() {\n%s    return 0\n}\n", s.User, s.User, alpineAppLauncher(s), s.Name, s.Name, start)
}

func alpineAppStep(s site.Site, o Options, requireReady bool) installer.Step {
	service := AlpineAppService(s)
	a := []installer.Action{
		installer.Run("sh", "-ec", "test -x /usr/bin/setpriv || apk add --no-cache setpriv; test -x /usr/bin/setpriv"),
		installer.Run("install", "-d", "-m", "0755", "-o", "root", "-g", "root", "/usr/local/libexec/mpn-app-launchers"),
	}
	switch s.Kind {
	case site.Node:
		a = append(a, installer.Run("sh", "-ec", `v=$(node --version); case "$v" in "v$1."*) ;; *) echo "Requested Node.js major is not installed" >&2; exit 1;; esac`, "mpn-node-version", s.NodeVersion))
	case site.Python:
		a = append(a, installer.Run("sh", "-ec", venvScript(s)))
	}
	a = append(a, installer.WriteFile(alpineAppLauncher(s), alpineAppScript(s, o), 0755),
		installer.WriteFile("/etc/init.d/"+service, alpineAppInit(s), 0755))
	// Go starts only after the website owner has uploaded an executable.
	if s.Kind == site.Go && !requireReady {
		a = append(a, installer.Run("sh", "-ec", `if runuser -u "$1" -- test -x "$2"; then rc-update add "$3" default; rc-service "$3" restart; else
if rc-service "$3" status >/dev/null 2>&1; then rc-service "$3" stop; fi
fi`, "mpn-go-start", s.User, s.Root+"/"+s.Entry, service))
	} else {
		a = append(a, installer.Run("rc-update", "add", service, "default"), installer.Run("rc-service", service, "restart"))
	}
	if requireReady || s.Kind != site.Go {
		args := []string{"curl", "--noproxy", "*", "--silent", "--show-error", "--output", "/dev/null", "--max-time", "2", "--write-out", "%{http_code}"}
		if s.UsesSocket() { args = append(args, "--unix-socket", site.AppSocket(s.Name), "http://localhost/") } else { args = append(args, fmt.Sprintf("http://127.0.0.1:%d/", s.NodePort)) }
		check := []string{"sh", "-ec", `service=$1; shift
for i in $(seq 1 15); do
  if rc-service "$service" status >/dev/null 2>&1 && code=$("$@"); then
    case "$code" in [234][0-9][0-9]) exit 0;; esac
  fi
  sleep 1
done
rc-service "$service" stop >&2 || true
rc-update del "$service" default >&2 || true
echo "Application did not answer HTTP requests" >&2
exit 1`, "mpn-app-ready", service}
		a = append(a, installer.Run(append(check, args...)...))
	}
	return installer.Step{Name: "Alpine application service", Actions: a}
}

func alpineDropAppStep(s site.Site) installer.Step {
	return installer.Step{Name: "Remove Alpine application service", Actions: []installer.Action{
		installer.Run("sh", "-ec", `service=$1
if [ -f "/etc/init.d/$service" ]; then
  if rc-service "$service" status >/dev/null 2>&1; then rc-service "$service" stop; fi
  if [ -L "/etc/runlevels/default/$service" ]; then rc-update del "$service" default; fi
  rm -f -- "/etc/init.d/$service"
fi`, "mpn-remove-app", AlpineAppService(s)),
		installer.Run("rm", "-f", alpineAppLauncher(s), "/var/log/mpn-app-"+s.Name+".log"),
		installer.Run("rm", "-rf", site.AppSocketDir(s.Name)),
	}}
}
