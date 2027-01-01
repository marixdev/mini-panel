package installer

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"mpn/internal/distro"
)

// BuildAlpinePanel keeps the isolated laboratory plan available for local tests.
func BuildAlpinePanel(osRelease, self string) (Plan, error) {
	return buildAlpinePanel(osRelease, self, true)
}

// Only the TLS frontend changes its bind address. The privileged helper, web
// socket, database browsers and managed SSH service are not exposed.
func buildAlpinePanel(osRelease, self string, loopbackOnly bool) (Plan, error) {
	if !distro.ExperimentalAlpine(osRelease) || !filepath.IsAbs(self) {
		return nil, fmt.Errorf("Alpine panel lab requires Alpine 3.25 and an absolute binary path")
	}
	frontend := alpinePanelNginx
	frontendName := "Loopback TLS frontend"
	if !loopbackOnly {
		frontend = strings.Replace(frontend, "listen 127.0.0.1:2610 ssl;", "listen 0.0.0.0:2610 ssl;\n    listen [::]:2610 ssl;", 1)
		frontendName = "Public TLS panel frontend (2610 only)"
	}
	return Plan{
		{"Experimental panel accounts and binary", []Action{
			Run("apk", "add", "--no-cache", "openrc", "nginx="+alpineNginxAPKVersion, "nginx-openrc="+alpineNginxAPKVersion, "openssl", "curl", "shadow", "runuser", "tar", "gzip", "openssh", "bash"),
			alpineNginxVersionCheck(),
			Run("sh", "-ec", alpinePanelAccounts),
			Run("install", "-d", "-o", "root", "-g", "root", "-m", "0755", "/var/lib/mpn"),
			Run("install", "-d", "-o", "mpn-web", "-g", "mpn-web", "-m", "0750", "/var/lib/mpn-web"),
			Run("install", "-m", "0755", self, "/usr/local/bin/mpn"),
		}},
		{"Loopback SSH for managed website accounts", []Action{
			WriteFile("/etc/ssh/mpn-lab.conf", alpineSSHConfig, 0600),
			WriteFile("/etc/init.d/mpn-ssh", alpineSSHService, 0755),
			Run("rc-update", "add", "mpn-ssh", "default"),
			Run("rc-service", "mpn-ssh", "start"),
		}},
		{"OpenRC root helper and isolated web listener", []Action{
			WriteFile("/etc/init.d/mpn-root", alpineRootService, 0755),
			WriteFile("/etc/init.d/mpn-web", alpineWebService, 0755),
			Run("rc-update", "add", "mpn-root", "default"),
			Run("rc-update", "add", "mpn-web", "default"),
			// Scripts are written in the same second as the previously cached SSH
			// dependency tree. Force discovery of both new services before boot.
			Run("rc-update", "-u"),
			Run("rc-service", "mpn-root", "start"),
			Run("rc-service", "mpn-web", "start"),
		}},
		{frontendName, []Action{
			Run("sh", "-ec", panelCertScript),
			WriteFile(AlpinePanelFront, frontend, 0644),
			Run("nginx", "-t"),
			Run("rc-update", "add", "nginx", "default"),
			Run("rc-service", "nginx", "restart"),
		}},
	}, nil
}

const alpinePanelAccounts = `set -eu
# Fresh disposable lab: refuse to adopt pre-existing accounts/groups.
if id mpn-web >/dev/null 2>&1 || grep -q '^mpn-web:' /etc/group || grep -q '^mpn-front:' /etc/group || grep -q '^mpn-site-ssh:' /etc/group; then
  echo 'panel lab requires fresh accounts' >&2; exit 1
fi
addgroup -S mpn-web
adduser -S -D -H -s /sbin/nologin -G mpn-web mpn-web
addgroup -S mpn-front
addgroup -S mpn-site-ssh
addgroup nginx mpn-front
`

// Explicitly limit Go's runtime only on small Alpine hosts (including cgroup
// v2 constrained test containers). These are soft GC targets, not hard caps.
const alpineGoMemory = `mpn_mem_kb="$(awk '/^MemTotal:/{print $2}' /proc/meminfo)"
mpn_cg="$(cat /sys/fs/cgroup/memory.max 2>/dev/null || true)"
if [ "${mpn_mem_kb:-0}" -gt 0 ] && [ "$mpn_mem_kb" -le 1048576 ]; then
    export GOGC=50 GOMEMLIMIT=48MiB
elif [ -n "$mpn_cg" ] && [ "$mpn_cg" != max ] && [ "$mpn_cg" -le 1073741824 ] 2>/dev/null; then
    export GOGC=50 GOMEMLIMIT=48MiB
fi
`

const alpineRootService = `#!/sbin/openrc-run
description="Experimental Mini Panel root helper"
supervisor=supervise-daemon
command=/usr/local/bin/mpn
command_args="root"
respawn_delay=2
respawn_max=5
respawn_period=60
output_log=/var/log/mpn-root.log
error_log=/var/log/mpn-root.log
depend() { need localmount; after networking; before nginx; }
start_pre() {
` + alpineGoMemory + `    checkpath -d -m 0755 -o root:root /run/mpn
}
`

const alpineWebService = `#!/sbin/openrc-run
description="Experimental unprivileged Mini Panel web"
supervisor=supervise-daemon
command=/usr/local/bin/mpn
command_args="web openrc"
respawn_delay=2
respawn_max=5
respawn_period=60
output_log=/var/log/mpn-web.log
error_log=/var/log/mpn-web.log
depend() { need mpn-root; before nginx; }
start_pre() {
` + alpineGoMemory + `    test -x "$command"
}
`

// This isolated service does not read or replace the host's sshd configuration.
const alpineSSHConfig = `ListenAddress 127.0.0.1
Port 22022
PidFile /run/mpn-ssh.pid
AddressFamily inet
HostKey /etc/ssh/ssh_host_ed25519_key
PermitRootLogin no
AllowGroups mpn-site-ssh
PasswordAuthentication yes
KbdInteractiveAuthentication no
PubkeyAuthentication yes
StrictModes yes
DisableForwarding yes
PermitUserEnvironment no
PermitUserRC no
Subsystem sftp internal-sftp
`

const alpineSSHService = `#!/sbin/openrc-run
description="Experimental Mini Panel loopback SSH"
supervisor=supervise-daemon
command=/usr/sbin/sshd
command_args="-D -e -f /etc/ssh/mpn-lab.conf"
respawn_delay=2
respawn_max=5
respawn_period=60
output_log=/var/log/mpn-ssh.log
error_log=/var/log/mpn-ssh.log
depend() { need net; }
start_pre() {
    checkpath -d -m 0755 -o root:root /run/sshd
    ssh-keygen -A || return 1
    /usr/sbin/sshd -t -f /etc/ssh/mpn-lab.conf
}
`

// Base TLS frontend. Public installs replace only the listener directives.
const alpinePanelNginx = `map $http_upgrade $mpn_lab_connection {
    default upgrade;
    '' close;
}
server {
    listen 127.0.0.1:2610 ssl;
    server_name localhost;
    ssl_certificate /etc/mpn/certs/_panel/fullchain.pem;
    ssl_certificate_key /etc/mpn/certs/_panel/privkey.pem;
    location ^~ /_pma/ { return 404; }
    location ^~ /_adminer/ { return 404; }
    location = /setup { access_log off; proxy_pass http://unix:/run/mpn-web/web.sock:; proxy_set_header Host $http_host; proxy_set_header X-Real-IP $remote_addr; proxy_set_header X-Forwarded-Proto https; }
    location / {
        proxy_pass http://unix:/run/mpn-web/web.sock:;
        proxy_http_version 1.1;
        proxy_set_header Upgrade $http_upgrade;
        proxy_set_header Connection $mpn_lab_connection;
        proxy_read_timeout 3600s;
        proxy_set_header Host $http_host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header CF-Connecting-IP "";
        proxy_set_header X-Forwarded-Proto https;
    }
}
`

// AlpinePanelFront is the managed Nginx TLS frontend on Alpine.
const AlpinePanelFront = "/etc/nginx/http.d/01-mpn-panel-lab.conf"

// AlpinePublicHTTPSPorts identifies only wildcard HTTPS listeners, not
// loopback-only listeners or the private sockets of the tools.
func AlpinePublicHTTPSPorts(config string) []int {
	var ports []int
	for _, line := range strings.Split(config, "\n") {
		f := strings.Fields(line)
		if len(f) < 3 || f[0] != "listen" || strings.TrimSuffix(f[2], ";") != "ssl" {
			continue
		}
		addr := f[1]
		if i := strings.LastIndexByte(addr, ':'); i >= 0 {
			switch addr[:i] {
			case "0.0.0.0", "[::]", "*":
				addr = addr[i+1:]
			default:
				continue
			}
		}
		n, err := strconv.Atoi(addr)
		if err == nil && n > 0 && n <= 65535 {
			ports = append(ports, n)
		}
	}
	return ports
}

func AlpinePanelPublic() bool {
	b, err := os.ReadFile(AlpinePanelFront)
	if err != nil {
		return false
	}
	for _, p := range AlpinePublicHTTPSPorts(string(b)) {
		if p == 2610 {
			return true
		}
	}
	return false
}
