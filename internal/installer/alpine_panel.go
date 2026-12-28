package installer

import (
	"fmt"
	"path/filepath"

	"mpn/internal/distro"
)

// BuildAlpinePanel is a loopback-only laboratory plan. This does not modify
// the supported installer or enable the panel for remote production access.
func BuildAlpinePanel(osRelease, self string) (Plan, error) {
	if !distro.ExperimentalAlpine(osRelease) || !filepath.IsAbs(self) {
		return nil, fmt.Errorf("Alpine panel lab requires Alpine 3.25 and an absolute binary path")
	}
	return Plan{
		{"Experimental panel accounts and binary", []Action{
			Run("apk", "add", "--no-cache", "openrc", "nginx", "nginx-openrc", "openssl", "curl", "shadow", "runuser", "tar", "gzip"),
			Run("sh", "-ec", alpinePanelAccounts),
			Run("install", "-d", "-o", "root", "-g", "root", "-m", "0755", "/var/lib/mpn"),
			Run("install", "-d", "-o", "mpn-web", "-g", "mpn-web", "-m", "0750", "/var/lib/mpn-web"),
			Run("install", "-m", "0755", self, "/usr/local/bin/mpn"),
		}},
		{"OpenRC root helper and isolated web listener", []Action{
			WriteFile("/etc/init.d/mpn-root", alpineRootService, 0755),
			WriteFile("/etc/init.d/mpn-web", alpineWebService, 0755),
			Run("rc-update", "add", "mpn-root", "default"),
			Run("rc-update", "add", "mpn-web", "default"),
			Run("rc-service", "mpn-root", "start"),
			Run("rc-service", "mpn-web", "start"),
		}},
		{"Loopback TLS frontend (laboratory only)", []Action{
			Run("sh", "-ec", panelCertScript),
			WriteFile("/etc/nginx/http.d/01-mpn-panel-lab.conf", alpinePanelNginx, 0644),
			Run("nginx", "-t"),
			Run("rc-update", "add", "nginx", "default"),
			Run("rc-service", "nginx", "restart"),
		}},
	}, nil
}

const alpinePanelAccounts = `set -eu
# Fresh disposable lab: refuse to adopt pre-existing accounts/groups.
if id mpn-web >/dev/null 2>&1 || grep -q '^mpn-web:' /etc/group || grep -q '^mpn-front:' /etc/group; then
  echo 'panel lab requires fresh accounts' >&2; exit 1
fi
addgroup -S mpn-web
adduser -S -D -H -s /sbin/nologin -G mpn-web mpn-web
addgroup -S mpn-front
addgroup nginx mpn-front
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
depend() { need net; }
start_pre() { checkpath -d -m 0755 -o root:root /run/mpn; }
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
depend() { need mpn-root; }
`

// This is intentionally not the full production vhost. It has no public
// bind, no file or terminal/SSH port claims, and no database browser.
const alpinePanelNginx = `server {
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
        proxy_set_header Host $http_host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header CF-Connecting-IP "";
        proxy_set_header X-Forwarded-Proto https;
    }
}
`
