package installer

import (
	_ "embed"
	"fmt"
	"slices"
	"strings"

	"mpn/internal/aptsrc"
	"mpn/internal/distro"
	"mpn/internal/security"
	"mpn/internal/site"
)

// The web tool of PostgreSQL: Adminer, the single-file release from its own GitHub page (checked against a hash fixed here), run by its
// own PHP-FPM pool under its own account, on a port of its own, and reachable only by somebody signed in to the panel. It is opened the
// way phpMyAdmin is (internal/web/adminer.go): the panel makes a temporary role for one database and a ticket for one minute; the plugin
// file below trades the ticket for the role over the panel's socket and signs Adminer in with it. Adminer's own login form is off.
// The look is the Mini Panel theme (adminer.css below), light or dark as the person picks, with the mark of Mini Panel in place of Adminer's.

const (
	adminerVersion = "6.3.2"
	// adminerSHA256 is the digest GitHub lists for the release file, and was checked against the downloaded file (2026-12-05).
	adminerSHA256 = "ce483970a327d069b1e07e979b1e5fe201f5ba831a6f133b16edb8e404fc8ee3"
	adminerURL    = "https://github.com/vrana/adminer/releases/download/v" + adminerVersion + "/adminer-" + adminerVersion + ".php"
	adminerPHP    = pmaPHP // 6.3 runs on 7.4 to 8.5; the same version as phpMyAdmin, so one FPM serves both

	adminerDir     = "/usr/share/mpn/adminer"
	adminerConf    = "/etc/mpn/adminer"
	adminerState   = "/var/lib/mpn-adminer"
	adminerAccount = "mpn-adminer"
	adminerMark    = "mpn adminer"
	adminerSocket  = "/run/php/mpn-adminer.sock"
	// AdminerConfFile is the nginx server of Adminer. Its name holds "adminer", which the firewall looks for (lockedPorts).
	AdminerConfFile = "/etc/nginx/conf.d/04-mpn-adminer.conf"
	// AdminerKeyFile is the key the plugin proves itself to the panel with.
	AdminerKeyFile = adminerConf + "/secret"
)

// AdminerVersionFile holds the version of Adminer that is installed; it is there only when the install finished.
const AdminerVersionFile = adminerDir + "/.mpn-version"

// AdminerPort is the port of Adminer: the third after the panel's (the first is phpMyAdmin, the second the web mail).
func AdminerPort(panelPort int) int { return panelPort + 3 }

func adminerPortFor(o Options, panelPort int) int {
	if o.AdminerPort > 0 {
		return o.AdminerPort
	}
	return AdminerPort(panelPort)
}

const adminerUserScript = `if id -u ` + adminerAccount + ` >/dev/null 2>&1; then [ "$(getent passwd ` + adminerAccount + ` | cut -d: -f5)" = '` + adminerMark + `' ] || { echo 'account ` + adminerAccount + ` already exists and was not created by mpn' >&2; exit 1; }; else useradd --system --user-group --no-create-home --home-dir /nonexistent --shell /usr/sbin/nologin --comment '` + adminerMark + `' ` + adminerAccount + `; fi
usermod -aG ` + adminerAccount + ` mpn-web
getent group ` + FrontGroup + ` >/dev/null || groupadd --system ` + FrontGroup + `
usermod -aG ` + FrontGroup + ` ` + adminerAccount + `
install -d -m 0755 /etc/mpn
install -d -o root -g ` + adminerAccount + ` -m 0750 ` + adminerConf + `
[ -s ` + AdminerKeyFile + ` ] || { head -c 64 /dev/urandom | base64 -w0 | tr -d '/+=' | cut -c1-48 > ` + AdminerKeyFile + `; }
chown root:` + adminerAccount + ` ` + AdminerKeyFile + `; chmod 0640 ` + AdminerKeyFile + `
install -d -o ` + adminerAccount + ` -g ` + adminerAccount + ` -m 0700 ` + adminerState + ` ` + adminerState + `/sessions ` + adminerState + `/tmp`

// adminerInstallScript puts the release in place as index.php, after its hash was checked, and leaves the files of mpn beside it.
const adminerInstallScript = `set -e
d=` + adminerDir + `
install -d -m 0755 "$d"
[ "$(cat "$d/.mpn-version" 2>/dev/null)" = '` + adminerVersion + `' ] && [ -s "$d/index.php" ] && exit 0
t=$(mktemp -d); trap 'rm -rf "$t"' EXIT
curl -fsSL --retry 3 --proto '=https' -o "$t/adminer.php" '` + adminerURL + `'
echo '` + adminerSHA256 + `  '"$t/adminer.php" | sha256sum -c - >/dev/null || { echo 'Adminer download does not match the expected hash; not installed' >&2; exit 1; }
install -m 0644 -o root -g root "$t/adminer.php" "$d/index.php"
echo '` + adminerVersion + `' > "$d/.mpn-version"
! command -v restorecon >/dev/null 2>&1 || restorecon -R "$d"`

func adminerPool() string {
	return `[mpn-adminer]
user = ` + adminerAccount + `
group = ` + adminerAccount + `
listen = ` + adminerSocket + `
listen.owner = ` + distro.WebUser() + `
listen.group = ` + distro.WebUser() + `
pm = ondemand
pm.max_children = 3
pm.process_idle_timeout = 20s
pm.max_requests = 200
request_terminate_timeout = 300s
php_admin_value[memory_limit] = 192M
php_admin_value[upload_max_filesize] = 64M
php_admin_value[post_max_size] = 64M
php_admin_value[max_execution_time] = 300
php_admin_value[open_basedir] = ` + adminerDir + `:` + adminerState + `:` + adminerConf + `
php_admin_value[session.save_path] = ` + adminerState + `/sessions
php_admin_value[upload_tmp_dir] = ` + adminerState + `/tmp
php_admin_value[sys_temp_dir] = ` + adminerState + `/tmp
php_admin_value[disable_functions] = exec,passthru,shell_exec,system,proc_open,popen,pcntl_exec,mail
php_admin_value[allow_url_fopen] = off
php_admin_value[allow_url_include] = off
php_admin_value[expose_php] = off
php_admin_value[session.use_strict_mode] = 1
php_admin_value[session.cookie_httponly] = 1
php_admin_value[session.cookie_secure] = 1
php_admin_value[session.gc_maxlifetime] = 1800
`
}

// adminerPlugin is adminer-plugins.php. Adminer includes it at start-up and uses the object it returns for its hooks.
//
//go:embed adminer/adminer-plugins.php
var adminerPlugin string

// adminerCSS is the Mini Panel theme for Adminer, light and dark, with the page shown without a visit at the end.
//
//go:embed adminer/adminer.css
var adminerCSS string

// AdminerFiles are the files mpn writes beside the release.
func AdminerFiles(panelPort int) map[string]string {
	repl := strings.NewReplacer("@BACKEND@", PanelSocket, "@PANELPORT@", fmt.Sprint(panelPort), "@KEYFILE@", AdminerKeyFile)
	return map[string]string{
		adminerDir + "/adminer-plugins.php": repl.Replace(strings.ReplaceAll(adminerPlugin, "@NOTICE@", browserNoticePHP)),
		adminerDir + "/adminer.css":         adminerCSS,
	}
}

// AdminerNginx is the server of Adminer on its own port. Every request is checked with the panel first; only index.php is run, and
// only the stylesheet and the panel's typeface are served besides it.
func AdminerNginx(panelPort, port int) string {
	p := fmt.Sprint(port)
	php := `auth_request /_mpn_auth;
        include fastcgi_params;
        fastcgi_param SCRIPT_FILENAME ` + adminerDir + `/index.php;
        fastcgi_param SCRIPT_NAME /index.php;
        fastcgi_param HTTPS on;
        fastcgi_pass unix:` + adminerSocket + `;
        fastcgi_read_timeout 300s;`
	return `server {
    listen ` + p + ` ssl;
    listen [::]:` + p + ` ssl;
    http2 on;
    server_name _;
    ` + security.OffInclude + `
    ssl_certificate ` + panelCert + `/fullchain.pem;
    ssl_certificate_key ` + panelCert + `/privkey.pem;
    root ` + adminerDir + `;
    client_max_body_size 64m;
    add_header X-Content-Type-Options nosniff always;
    add_header Referrer-Policy same-origin always;
    add_header Strict-Transport-Security "max-age=31536000" always;
    add_header Cache-Control "no-store" always;
    server_tokens off;

    # Is this visitor signed in to the panel?
    ` + panelAuthLocation() + `
    error_page 401 = @mpn_login;
    location @mpn_login { return 302 https://$host:` + fmt.Sprint(panelPort) + `/login; }

    location = / {
        ` + php + `
    }
    location = /index.php {
        ` + php + `
    }
    location = /adminer.css {
        auth_request /_mpn_auth;
        try_files $uri =404;
    }
    # JetBrains Mono, from the panel, which serves it to anybody.
    location ~ ^/static/jbmono-[a-z-]+\.woff2$ {
        proxy_pass ` + PanelUpstream + `;
        proxy_set_header Host localhost;
    }
    location / { return 404; }
}
`
}

const adminerCleanService = `[Unit]
Description=mpn drops the temporary roles of Adminer that have expired

[Service]
Type=oneshot
ExecStart=` + mpnBinary + ` db adminerclean -apply
`

const adminerCleanTimer = `[Unit]
Description=mpn sweep of the temporary roles of Adminer

[Timer]
OnCalendar=*:0/5
Persistent=true

[Install]
WantedBy=timers.target
`

// adminerPHPActions install PHP 8.3 with what Adminer needs, unless the PHP versions of the machine have it already (the driver of
// PostgreSQL is added either way by PostgresPlan).
func adminerPHPActions(o Options) ([]Action, error) {
	exts := []string{"fpm", "cli", "pgsql", "mbstring", "xml", "curl"}
	if slices.Contains(o.PHPVersions, adminerPHP) {
		return []Action{aptInstall(distro.PHPPackages(adminerPHP, exts)...)}, nil
	}
	if o.Target.EL() {
		php, err := elPHPStep(Options{Target: o.Target, Profile: o.Profile, PHPVersions: []string{adminerPHP}})
		if err != nil {
			return nil, err
		}
		return append(php.Actions, aptInstall(distro.PHPPackages(adminerPHP, exts)...)), nil
	}
	src := aptsrc.PHP(o.Target)
	acts := []Action{}
	if len(o.PHPVersions) == 0 { // nothing has set the repository up
		acts = append(acts,
			Run("curl", "-fsSL", "--retry", "3", "-o", src.KeyFile, src.KeyURL),
			WriteFile(src.Path(), src.Content, 0o644),
			aptUpdate())
	}
	return append(acts, aptInstall(distro.PHPPackages(adminerPHP, exts)...)), nil
}

// AdminerPlan installs Adminer on a machine whose panel is running, and lets the panel know (it restarts a few seconds later with
// "-adminer-port"). o needs Target, Profile, PanelPort and the PHP versions that are installed.
func AdminerPlan(o Options) (Plan, error) {
	if o.PanelPort == 0 {
		o.PanelPort = 2610
	}
	if !slices.Contains(site.PHPVersions, adminerPHP) {
		return nil, fmt.Errorf("php %s is not offered", adminerPHP)
	}
	port := adminerPortFor(o, o.PanelPort)
	if port < 1024 || port > 65535 || port == PanelBackendPort || port == o.PanelPort || port == pmaPortFor(o, o.PanelPort) {
		return nil, fmt.Errorf("Adminer would need port %d, which is taken by the panel", port)
	}
	php, err := adminerPHPActions(o)
	if err != nil {
		return nil, err
	}
	acts := append([]Action{Run("sh", "-c", adminerUserScript)}, php...)
	if o.Profile.Economy && !slices.Contains(o.PHPVersions, adminerPHP) {
		acts = append(acts, WriteFile(distro.PHPConfDir(adminerPHP)+"99-mpn.ini", o.Profile.OpcacheINIFor(adminerPHP), 0o644), Run("sh", "-c", fmt.Sprintf("[ ! -e %[1]swww.conf ] || mv %[1]swww.conf %[1]swww.conf.disabled", distro.PHPPoolDir(adminerPHP))))
	}
	acts = append(acts, Run("sh", "-c", adminerInstallScript))
	files := AdminerFiles(o.PanelPort)
	for _, f := range []string{adminerDir + "/adminer-plugins.php", adminerDir + "/adminer.css"} {
		acts = append(acts, WriteFile(f, files[f], 0o644))
	}
	acts = append(acts,
		WriteFile(distro.PHPPoolDir(adminerPHP)+"mpn-adminer.conf", o.Profile.BrowserPool(adminerPool()), 0o644),
		Run(distro.PHPFPMBinary(adminerPHP), "-t"),
		Run("systemctl", "enable", distro.PHPService(adminerPHP)),
		Run("systemctl", "restart", distro.PHPService(adminerPHP)),
	)
	if o.Target.EL() {
		acts = append(acts, Run("sh", "-c", `command -v semanage >/dev/null || exit 0
semanage fcontext -a -t httpd_sys_rw_content_t '`+adminerState+`(/.*)?' 2>/dev/null || semanage fcontext -m -t httpd_sys_rw_content_t '`+adminerState+`(/.*)?'
restorecon -R `+adminerState+`
semanage port -a -t http_port_t -p tcp `+fmt.Sprint(port)+` 2>/dev/null || semanage port -m -t http_port_t -p tcp `+fmt.Sprint(port)))
	}
	acts = append(acts,
		WriteFile(AdminerConfFile, AdminerNginx(o.PanelPort, port), 0o644),
		Run("nginx", "-t"),
		ReloadNginx(),
		WriteFile("/etc/systemd/system/mpn-adminer-clean.service", adminerCleanService, 0o644),
		WriteFile("/etc/systemd/system/mpn-adminer-clean.timer", adminerCleanTimer, 0o644),
		Run("systemctl", "daemon-reload"),
		Run("systemctl", "enable", "--now", "mpn-adminer-clean.timer"),
	)
	// A panel installed before Adminer existed has a server block that does not close /_adminer/ to the Internet. The line is added
	// before the plan tells the panel about Adminer, so the path the plugin trades tickets on is never open on the public port.
	closeAdminer := `f=` + PanelConfFile + `; [ -f "$f" ] || exit 0; grep -q 'location ^~ /_adminer/' "$f" && exit 0
cp -p "$f" "$f.mpn-old"
sed -i 's|^\( *\)location ^~ /_pma/ { return 404; }$|&\n\1location ^~ /_adminer/ { return 404; }|' "$f"
grep -q 'location ^~ /_adminer/' "$f" || { mv "$f.mpn-old" "$f"; echo 'the panel server block has no /_pma/ line to put /_adminer/ beside; Adminer is not switched on' >&2; exit 1; }
nginx -t || { mv "$f.mpn-old" "$f"; exit 1; }
rm -f "$f.mpn-old"`
	acts = append(acts, Run("sh", "-c", closeAdminer), ReloadNginx())
	patch := `grep -q -- ' -adminer-port ' ` + WebUnitFile + ` || sed -i 's|^\(ExecStart=.*\)$|\1 -adminer-port ` + fmt.Sprint(port) + `|' ` + WebUnitFile
	return Plan{
		{Name: "Adminer " + adminerVersion, Actions: acts},
		{Name: "Adminer: tell the panel", Actions: []Action{
			Run("sh", "-c", patch),
			Run("systemctl", "daemon-reload"),
			Run("systemd-run", "--quiet", "--collect", "--on-active=4", "--unit=mpn-web-restart", "systemctl", "restart", "mpn-web"),
		}},
	}, nil
}

// AdminerRemovePlan removes Adminer: its temporary roles, files, pool, nginx server, sweep, account and the flag of the panel.
func AdminerRemovePlan() Plan {
	return Plan{{Name: "remove Adminer", Actions: []Action{
		Run("sh", "-c", mpnBinary+" db adminerclean -all -apply || true"),
		Run("sh", "-c", "systemctl disable --now mpn-adminer-clean.timer 2>/dev/null || true"),
		Run("rm", "-f", "/etc/systemd/system/mpn-adminer-clean.service", "/etc/systemd/system/mpn-adminer-clean.timer"),
		Run("rm", "-f", AdminerConfFile, distro.PHPPoolDir(adminerPHP)+"mpn-adminer.conf"),
		Run("nginx", "-t"),
		ReloadNginx(),
		Run("sh", "-c", stopUnusedFPM(adminerPHP)+" || true"),
		Run("sh", "-c", "systemctl try-restart "+distro.PHPService(adminerPHP)+" 2>/dev/null || true"),
		Run("rm", "-rf", adminerDir, adminerConf, adminerState),
		Run("sh", "-c", `if getent passwd `+adminerAccount+` | cut -d: -f5 | grep -qx '`+adminerMark+`'; then userdel `+adminerAccount+`; fi; getent group `+adminerAccount+` >/dev/null && groupdel `+adminerAccount+` 2>/dev/null || true`),
		Run("sh", "-c", `sed -i 's| -adminer-port [0-9]*||' `+WebUnitFile),
		Run("systemctl", "daemon-reload"),
		Run("systemd-run", "--quiet", "--collect", "--on-active=4", "--unit=mpn-web-restart", "systemctl", "restart", "mpn-web"),
	}}}
}
