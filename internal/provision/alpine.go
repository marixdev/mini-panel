package provision

import (
	"fmt"
	"os"
	"strings"

	"mpn/internal/distro"
	"mpn/internal/installer"
	"mpn/internal/site"
	"mpn/internal/vhost"
)

// AlpineValidate deliberately limits the experimental lifecycle to configurations
// we can safely provision without invoking the systemd-based paths.
func AlpineValidate(s site.Site) error {
	if err := s.Validate(); err != nil {
		return err
	}
	wantRoot := site.RootFor(s.User, site.AppDocumentRoot(s.App))
	if !site.ValidName(s.User) || strings.HasPrefix(s.User, "mpn-") || s.Root != wantRoot {
		return fmt.Errorf("Alpine sites require a dedicated non-system account and its htdocs root")
	}
	if s.App != "" && !site.AppPHPCompatible(s.App, s.PHPVersion) {
        return fmt.Errorf("PHP %s is incompatible with %s", s.PHPVersion, s.App)
    }
    if s.Kind == site.PHP && !distro.AlpinePHP(s.PHPVersion) {
		return fmt.Errorf("Alpine PHP requires a listed PHP version")
	}
	if appKind(s.Kind) && s.MemMB != 0 {
		return fmt.Errorf("custom hard application memory limits are not yet supported on Alpine")
	}
	if (s.Kind == site.Node || s.Kind == site.Python) && !s.UsesSocket() {
		return fmt.Errorf("Alpine Node.js and Python require an isolated Unix socket")
	}
	if distro.AlpineSourcePHP(s.PHPVersion) {
		for id := range s.PHPExtensions {
			if !distro.AlpineSourceExtension(id) {
				return fmt.Errorf("source PHP module %q cannot be overridden", id)
			}
		}
	}
	if (s.TLS && s.SSLMode != site.SSLCustom && s.SSLMode != site.SSLLetsEncrypt) || s.CustomVhost != "" || s.Webmail || (s.App != "" && (!site.ValidApp(s.App) || s.Kind != site.PHP || !distro.AlpinePHP(s.PHPVersion))) || s.WWW != "" {
		return fmt.Errorf("custom vhosts, aliases, webmail or the requested application/runtime are unavailable on Alpine")
	}
	return nil
}

func AlpinePHPSocket(s site.Site) string {
	if s.PHPProfileName() != "" {
		return s.PHPProfileSocket()
	}
	return "/run/" + distro.Alpine.PHPService(s.PHPVersion) + "/mpn-site-" + s.Name + ".sock"
}

func AlpineVhostPath(s site.Site) string { return "/etc/nginx/http.d/mpn-site-" + s.Name + ".conf" }

// Aliases keep the repair command and provisioner on the installer defaults.
const AlpinePublicDefault = installer.AlpinePublicDefault
const AlpinePublicDefaultText = installer.AlpinePublicDefaultText

func AlpinePublicEnabled() bool {
	b, err := os.ReadFile(AlpinePublicDefault)
	return err == nil && string(b) == AlpinePublicDefaultText
}

// AlpineVhost uses the public defaults installed by the production installer.
// Isolated laboratory plans retain their private listeners.
func AlpineVhost(s site.Site) (string, error) {
	return AlpineVhostFor(s, AlpinePublicEnabled())
}

// AlpineVhostFor renders only website listeners, not panel, SSH or database ports.
func AlpineVhostFor(s site.Site, public bool) (string, error) {
	if err := AlpineValidate(s); err != nil {
		return "", err
	}
	names := strings.Join(s.Hostnames, " ")
	if s.TLS && s.SSLMode == site.SSLLetsEncrypt && !public {
		return "", fmt.Errorf("enable public Alpine websites before automatic TLS")
	}
	httpListen, httpsListen := "    listen 127.0.0.1:80;\n", "    listen 127.0.0.1:443 ssl;\n"
	challenge := ""
	if public {
		httpListen, httpsListen = "    listen 80;\n    listen [::]:80;\n", "    listen 443 ssl;\n    listen [::]:443 ssl;\n"
		challenge = "    location ^~ /.well-known/acme-challenge/ { root /var/lib/mpn/acme; default_type text/plain; try_files $uri =404; }\n"
	}
	head := "server {\n"
	if s.TLS {
		if !s.AllowHTTP {
			if public {
				head = fmt.Sprintf("server {\n%s    server_name %s;\n%s    location / { return 301 https://%s$request_uri; }\n}\nserver {\n", httpListen, names, challenge, s.Primary())
			} else {
				head = fmt.Sprintf("server {\n%s    server_name %s;\n    return 301 https://%s$request_uri;\n}\nserver {\n", httpListen, names, s.Primary())
			}
		} else {
			head += httpListen
		}
		head += httpsListen + fmt.Sprintf("    ssl_certificate %s/fullchain.pem;\n    ssl_certificate_key %s/privkey.pem;\n    ssl_protocols TLSv1.2 TLSv1.3;\n", CertDir(s.Name), CertDir(s.Name))
	} else {
		head += httpListen
	}
	head += fmt.Sprintf("    server_name %s;\n    root %s;\n    access_log %s/access.log;\n    error_log %s/error.log;\n    disable_symlinks on from=/home;\n    location ~ /\\. { deny all; }\n", names, s.Root, LogDir(s.Name), LogDir(s.Name))
	head += challenge
	if s.Speed {
		head += "    pagespeed on;\n    pagespeed FileCachePath /var/cache/ngx_pagespeed;\n    pagespeed RewriteLevel CoreFilters;\n    pagespeed EnableFilters remove_comments,collapse_whitespace;\n"
	}
	head += vhost.MailAutoconfigLocation() + "\n"
	if s.Kind == site.Static {
		return head + "    index index.html;\n    location ~* \\.(?:php[0-9]*|phtml|phar|inc)(?:[./]|$) { return 404; }\n    location / { try_files $uri $uri/ =404; }\n}\n", nil
	}
	if s.Kind == site.Proxy || appKind(s.Kind) {
		return head + fmt.Sprintf("    location / {\n        proxy_pass %s;\n        proxy_http_version 1.1;\n        proxy_set_header Host $host;\n        proxy_set_header X-Real-IP $remote_addr;\n        proxy_set_header X-Forwarded-For $remote_addr;\n        proxy_set_header X-Forwarded-Proto $scheme;\n    }\n}\n", s.ProxyTarget()), nil
	}
	// Block credentials and uploads that contain executable PHP even before an app is marked installed.
	head += "    location ~* ^/wp-config\\.php(?:/|$) { deny all; }\n    location ~* ^/wp-content/uploads/.*\\.php(?:/|$) { deny all; }\n"
	if s.Apache() {
		if s.App == "phpbb" { head += alpinePHPBBProtection(s) }
		return head + fmt.Sprintf(`    client_max_body_size %s;
    location ~* \.(?:php[0-9]+|phtml|phar|inc)(?:[./]|$) { return 404; }
    location / {
        proxy_pass http://unix:%s:;
        proxy_http_version 1.1;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $remote_addr;
        proxy_set_header X-Forwarded-Proto $scheme;
        proxy_set_header Connection "";
        proxy_read_timeout %ds;
    }
}
`, s.BodyLimit(), site.ApacheSocket(s.Name), s.RequestSeconds()), nil
	}
	if s.App == "phpbb" { return alpinePHPBBVhost(s, head), nil }
	return head + fmt.Sprintf(`    index index.php index.html;
    client_max_body_size %s;
    location / { try_files $uri $uri/ /index.php?$query_string; }
    location ~ \.php$ {
        try_files $uri =404;
        include fastcgi_params;
        fastcgi_param SCRIPT_FILENAME $document_root$fastcgi_script_name;
        fastcgi_param HTTPS $https if_not_empty;
        fastcgi_pass unix:%s;
        fastcgi_read_timeout %ds;
    }
    location ~* \.(?:php[0-9]*|phtml|phar|inc)(?:[./]|$) { return 404; }
}
`, s.BodyLimit(), AlpinePHPSocket(s), s.RequestSeconds()), nil
}

func AlpinePoolPath(s site.Site) string {
	return distro.Alpine.PHPPoolDir(s.PHPVersion) + "mpn-site-" + s.Name + ".conf"
}

func AlpinePool(s site.Site, o Options) string {
	// Use the Alpine memory policy before rendering the per-site pool.
	o.Profile = o.Profile.AlpineLowMemory()
	// Preserve website-specific PHP settings and explicit Alpine socket owner.
	text := PHPPool(s, o)
	text = strings.Replace(text, "listen = "+s.NginxPHPSocket(), "listen = "+AlpinePHPSocket(s), 1)
	text = strings.Replace(text, "["+s.Name+"]", "[mpn-site-"+s.Name+"]", 1)
    if distro.AlpineSourcePHP(s.PHPVersion) && s.App == "phpbb" {
        // Source PHP is not compiled with Alpine MariaDB\'s default Unix socket.
        text += "\nphp_admin_value[mysqli.default_socket] = /run/mysqld/mysqld.sock\nphp_admin_value[pdo_mysql.default_socket] = /run/mysqld/mysqld.sock\n"
    }
	if s.Apache() {
		return strings.Replace(text, "listen = "+site.ApachePHPSocket(s.Name), "listen = "+AlpinePHPSocket(s), 1)
	}
	text = strings.Replace(text, "listen.owner = "+distro.WebUser(), "listen.owner = nginx", 1)
	text = strings.Replace(text, "listen.group = "+distro.WebUser(), "listen.group = nginx\nlisten.mode = 0660", 1)
	return text
}

func AlpinePlan(s site.Site, o Options) (installer.Plan, error) {
	conf, err := AlpineVhost(s)
	if err != nil {
		return nil, err
	}
	if o.TLS && !s.TLS {
		return nil, fmt.Errorf("install a custom certificate before enabling Alpine TLS")
	}
	// shadow supplies useradd/userdel; runuser copies the welcome page as the
	// site account. Neither root nor nginx follows user-created symlinks.
	plan := installer.Plan{{Name: "Alpine account and directories", Actions: []installer.Action{
		installer.Run("sh", "-ec", alpineCreateAccount(s)),
		installer.Run("chmod", "711", "/home/"+s.User),
		createRootAction(s.User, s.Root),
		logDirAction(s),
	}}}
	if step, ok := defaultPageStep(s); ok {
		plan = append(plan, step)
	}
	if s.Kind == site.PHP {
		plan = append(plan, alpinePoolStep(s, o))
		if s.Apache() {
			step, err := alpineApacheStep(s, o)
			if err != nil {
				return nil, err
			}
			plan = append(plan, step)
		}
	}
	if appKind(s.Kind) {
		plan = append(plan, alpineAppStep(s, o, false))
	}
	return append(plan, installer.Step{Name: "Alpine nginx vhost", Actions: []installer.Action{
		installer.WriteFile(AlpineVhostPath(s), conf, 0644),
		installer.Run("nginx", "-t"),
		installer.Run("rc-service", "nginx", "reload"),
	}}), nil
}

// Refuse pre-existing unmarked identities, groups or home directories.
func alpineCreateAccount(s site.Site) string {
	return fmt.Sprintf(`if id -u %[1]s >/dev/null 2>&1; then
  [ "$(id -u %[1]s)" -ne 0 ] && [ "$(getent passwd %[1]s | cut -d: -f5)" = '%[2]s' ] &&
  [ "$(getent passwd %[1]s | cut -d: -f6)" = /home/%[1]s ] || { echo 'unmanaged site account' >&2; exit 1; }
else
  [ ! -e /home/%[1]s ] && [ ! -L /home/%[1]s ] && ! getent group %[1]s >/dev/null || { echo 'existing home or group' >&2; exit 1; }
  useradd --user-group --groups mpn-site-ssh --create-home --home-dir /home/%[1]s --shell /sbin/nologin --comment '%[2]s' %[1]s
fi
[ -d /home/%[1]s ] && [ ! -L /home/%[1]s ] && [ "$(stat -c %%u /home/%[1]s)" = "$(id -u %[1]s)" ]`, s.User, accountMark(s.Name))
}

func AlpineRemovePlan(s site.Site, purge bool) (installer.Plan, error) {
	if err := AlpineValidate(s); err != nil {
		return nil, err
	}
	plan := installer.Plan{{Name: "Remove Alpine nginx vhost", Actions: []installer.Action{
		installer.Run("nginx", "-t"),
		installer.Run("rm", "-f", AlpineVhostPath(s)),
		installer.Run("nginx", "-t"),
		installer.Run("rc-service", "nginx", "reload"),
	}}}
	if s.Apache() {
		plan = append(plan, alpineDropApacheStep(s))
	}
	if s.Kind == site.PHP {
		plan = append(plan, alpineDropPoolStep(s))
	}
	if appKind(s.Kind) {
		plan = append(plan, alpineDropAppStep(s))
	}
	if purge {
		plan = append(plan, installer.Step{Name: "Remove marked account and files", Actions: []installer.Action{
			installer.Run("sh", "-ec", fmt.Sprintf(`if id -u %[1]s >/dev/null 2>&1; then
  [ "$(id -u %[1]s)" -ne 0 ] && [ "$(getent passwd %[1]s | cut -d: -f5)" = '%[2]s' ] && [ "$(getent passwd %[1]s | cut -d: -f6)" = /home/%[1]s ] || { echo 'refusing unmanaged account' >&2; exit 1; }
  userdel -r %[1]s
fi`, s.User, accountMark(s.Name))),
			installer.Run("rm", "-rf", LogDir(s.Name)),
		}})
	}
	return append(plan, installer.Step{Name: "Remove site certificates", Actions: []installer.Action{installer.Run("rm", "-rf", CertDir(s.Name))}}), nil
}

// AlpineVhostPlan switches a provisioned site without recreating its account or pool.
func AlpineVhostPlan(s site.Site) (installer.Plan, error) {
	conf, err := AlpineVhost(s)
	if err != nil {
		return nil, err
	}
	return installer.Plan{{Name: "Alpine nginx vhost", Actions: []installer.Action{
		installer.WriteFile(AlpineVhostPath(s), conf, 0644),
		installer.Run("nginx", "-t"),
		installer.Run("rc-service", "nginx", "reload"),
	}}}, nil
}

// AlpineTLSPlan installs an already checked custom certificate, then tests and reloads nginx.
func AlpineTLSPlan(s site.Site, chain, key []byte) (installer.Plan, error) {
	if !s.TLS || (s.SSLMode != site.SSLCustom && s.SSLMode != site.SSLLetsEncrypt) {
		return nil, fmt.Errorf("Alpine TLS requires a certificate mode")
	}
	if s.SSLMode == site.SSLLetsEncrypt && !AlpinePublicEnabled() {
		return nil, fmt.Errorf("publish Alpine websites first")
	}
	p, err := AlpineVhostPlan(s)
	if err != nil {
		return nil, err
	}
	dir := CertDir(s.Name)
	return append(installer.Plan{{Name: "Alpine site certificate", Actions: []installer.Action{
		installer.Run("install", "-d", "-m", "0700", "-o", "root", "-g", "root", dir),
		installer.WriteFile(dir+"/fullchain.pem", string(chain), 0644),
		installer.WriteFile(dir+"/privkey.pem", string(key), 0600),
	}}}, p...), nil
}

// alpinePoolStep creates only the target pool, checks it before starting FPM,
// and waits for its version-specific socket before nginx is switched.
func alpinePoolStep(s site.Site, o Options) installer.Step {
	if s.PHPProfileName() != "" {
		return alpineProfileStep(s, o)
	}
	service := distro.Alpine.PHPService(s.PHPVersion)
	return installer.Step{Name: "PHP " + s.PHPVersion + " pool", Actions: []installer.Action{
		installer.WriteFile(AlpinePoolPath(s), AlpinePool(s, o), 0644),
		installer.Run("sh", "-ec", fmt.Sprintf("[ ! -e %[1]swww.conf ] || mv %[1]swww.conf %[1]swww.conf.disabled", distro.Alpine.PHPPoolDir(s.PHPVersion))),
		installer.Run(distro.Alpine.PHPFPMBinary(s.PHPVersion), "-t"),
		installer.Run("rc-update", "add", service, "default"),
		installer.Run("rc-service", service, "restart"),
		installer.Run("sh", "-ec", `socket=$1
for i in $(seq 1 15); do
  if test -S "$socket"; then exit 0; fi
  sleep 1
done
echo "PHP-FPM socket did not become ready" >&2
exit 1`, "mpn-pool-ready", AlpinePHPSocket(s)),
	}}
}

func alpineDropPoolStep(s site.Site) installer.Step {
	if s.PHPProfileName() != "" {
		return alpineDropProfileStep(s)
	}
	return installer.Step{Name: "Remove PHP pool", Actions: []installer.Action{
		installer.Run("rm", "-f", AlpinePoolPath(s)),
		installer.Run("sh", "-ec", fmt.Sprintf(`if ls %[1]s*.conf >/dev/null 2>&1; then
  %[2]s -t
  rc-service %[3]s restart
else
  if rc-service %[3]s status >/dev/null 2>&1; then rc-service %[3]s stop; fi
  if [ -L /etc/runlevels/default/%[3]s ]; then rc-update del %[3]s default; fi
fi`, distro.Alpine.PHPPoolDir(s.PHPVersion), distro.Alpine.PHPFPMBinary(s.PHPVersion), distro.Alpine.PHPService(s.PHPVersion))),
	}}
}

// AlpineChangePlan updates a provisioned static/PHP website in place.
// Different PHP versions have different sockets, so start and test the
// target before switching nginx; retire the old pool only after the switch.
// Never recreate home directories, welcome files, certificates or databases.
func AlpineChangePlan(old, cur site.Site, o Options) (installer.Plan, error) {
	if err := AlpineValidate(old); err != nil {
		return nil, err
	}
	if err := AlpineValidate(cur); err != nil {
		return nil, err
	}
	if old.Name != cur.Name || old.User != cur.User || old.Root != cur.Root || old.Generation != cur.Generation {
		return nil, fmt.Errorf("Alpine settings must preserve site identity and document root")
	}
	if old.Kind != cur.Kind && (old.App != "" || cur.App != "") {
		return nil, fmt.Errorf("changing the type of an application-managed Alpine site is not supported")
	}
	if o.TLS && !cur.TLS {
		return nil, fmt.Errorf("install a custom certificate before enabling Alpine TLS")
	}
	var plan installer.Plan
	if cur.Kind == site.PHP {
		plan = append(plan, alpinePoolStep(cur, o))
		if cur.Apache() {
			step, err := alpineApacheStep(cur, o)
			if err != nil {
				return nil, err
			}
			plan = append(plan, step)
		}
	}
	if appKind(cur.Kind) {
		plan = append(plan, alpineAppStep(cur, o, true))
	}
	vhost, err := AlpineVhostPlan(cur)
	if err != nil {
		return nil, err
	}
	plan = append(plan, vhost...)
	if old.Apache() && !cur.Apache() {
		plan = append(plan, alpineDropApacheStep(old))
	}
	if old.Kind == site.PHP && (cur.Kind != site.PHP || alpinePHPIdentity(old) != alpinePHPIdentity(cur)) {
		plan = append(plan, alpineDropPoolStep(old))
	}
	if appKind(old.Kind) && !appKind(cur.Kind) {
		plan = append(plan, alpineDropAppStep(old))
	}
	return plan, nil
}
