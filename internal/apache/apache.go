// Package apache renders the opt-in, per-site Apache backend. No HTTP listener is
// placed in the host network: systemd-socket-proxyd joins this site's private
// network namespace and forwards a root-owned front-end Unix socket to Apache.
package apache

import (
	"fmt"
	"mpn/internal/distro"
	"mpn/internal/site"
	"strings"
)

func Unit(s site.Site) string       { return "mpn-apache-" + s.Name + ".service" }
func Front(s site.Site) string      { return "mpn-apache-front-" + s.Name }
func ConfigPath(s site.Site) string { return "/etc/mpn-apache/" + s.Name + ".conf" }

// Apache's listener exists only inside a site's private network namespace.
func endpoint() string {
	if distro.IsEL() {
		// SELinux already labels 8443 as http_port_t.
		return "127.0.0.1:8443"
	}
	return "127.0.0.1:8081"
}

func binary() string {
	if distro.IsEL() {
		return "/usr/sbin/httpd"
	}
	return "/usr/sbin/apache2"
}

// Config uses a closed module list, not the distro's conf-enabled directory.
// Applications cannot load modules, select another account or change Listen.
func Config(s site.Site) (string, error) {
	return config(s, distro.Current(), site.ApachePHPSocket(s.Name))
}

// AlpineConfig uses the OpenRC site's PHP socket, not systemd's directory.
func AlpineConfig(s site.Site, phpSocket string) (string, error) {
	return config(s, distro.Alpine, phpSocket)
}

func config(s site.Site, family distro.Family, phpSocket string) (string, error) {
	if err := s.Validate(); err != nil {
		return "", err
	}
	if !s.Apache() {
		return "", fmt.Errorf("Apache requires a PHP site with backend apache")
	}
	var b strings.Builder
	listen := "127.0.0.1:8081"
	if family == distro.EL {
		listen = "127.0.0.1:8443"
	}
	fmt.Fprintf(&b, "ServerRoot /etc/mpn-apache\nServerName %s\nListen %s\nPidFile /run/mpn-apache-%s/httpd.pid\nDefaultRuntimeDir /run/mpn-apache-%s\n", s.Primary(), listen, s.Name, s.Name)
	moduleDir := "/usr/lib/apache2/modules"
	if family == distro.EL {
		moduleDir = "/usr/lib64/httpd/modules"
		fmt.Fprintf(&b, "LoadModule unixd_module %s/mod_unixd.so\n", moduleDir)
	}
	if family == distro.Alpine {
		moduleDir = "/usr/lib/apache2"
		fmt.Fprintf(&b, "LoadModule unixd_module %s/mod_unixd.so\n", moduleDir)
	}
	for _, m := range []string{"mpm_event", "authz_core", "authz_host", "dir", "mime", "alias", "rewrite", "headers", "expires", "setenvif", "remoteip", "proxy", "proxy_fcgi"} {
		fmt.Fprintf(&b, "LoadModule %s_module %s/mod_%s.so\n", m, moduleDir, m)
	}
	fmt.Fprintf(&b, `User %[1]s
Group %[1]s
ServerTokens Prod
ServerSignature Off
TraceEnable Off
ProxyRequests Off
KeepAlive Off
Timeout %[2]d
ErrorLog syslog:local6
LogLevel warn
TypesConfig /etc/mime.types
DirectoryIndex index.php index.html index.htm
StartServers 1
ServerLimit 1
ThreadsPerChild 8
ThreadLimit 8
MinSpareThreads 4
MaxSpareThreads 16
MaxRequestWorkers 8
MaxConnectionsPerChild 1000
RemoteIPHeader X-Real-IP
RemoteIPInternalProxy 127.0.0.1
<Directory />
    AllowOverride None
    Options None
    Require all denied
</Directory>
<VirtualHost %[7]s>
    ServerName default.invalid
    <Location />
        Require all denied
    </Location>
</VirtualHost>
<VirtualHost %[7]s>
    ServerName %[3]s
    ServerAlias %[4]s
    DocumentRoot "%[5]s"
    Redirect 204 /__mpn_apache_health
    <Directory "%[5]s">
        Options SymLinksIfOwnerMatch
        AllowOverride None
        AllowOverrideList Redirect RedirectMatch RewriteEngine RewriteCond RewriteRule RewriteBase RewriteOptions Header ExpiresActive ExpiresByType ExpiresDefault ErrorDocument DirectoryIndex Require "<IfModule" "<Files" "<FilesMatch" "<RequireAll" "<RequireAny" "<RequireNone"
        Require all granted
        AcceptPathInfo On
        CGIPassAuth On
    </Directory>
    <FilesMatch "^\\.">
        Require all denied
    </FilesMatch>
    <FilesMatch "\\.php$">
        SetHandler "proxy:unix:%[6]s|fcgi://localhost/"
    </FilesMatch>
    ProxyFCGISetEnvIf "req('X-Forwarded-Proto') == 'https'" HTTPS on
</VirtualHost>
`, s.User, s.RequestSeconds(), s.Primary(), strings.Join(s.Hostnames, " "), s.Root, phpSocket, listen)
	result := b.String()
    if family == distro.Alpine && s.App != "" {
        result = strings.Replace(result, "        AllowOverride None\n        AllowOverrideList", "        AllowOverride Options=Indexes,MultiViews\n        AllowOverrideList", 1)
        if s.App != "phpbb" {
            result = strings.Replace(result, "        AcceptPathInfo On", "        FallbackResource /index.php\n        AcceptPathInfo On", 1)
        } else {
            result = strings.Replace(result, "        AcceptPathInfo On", "        FallbackResource /app.php\n        AcceptPathInfo On", 1)
            if !s.AppReady {
                result = strings.Replace(result, "    <FilesMatch", fmt.Sprintf("    <Directory %q>\n        DirectoryIndex app.php\n        FallbackResource /install/app.php\n    </Directory>\n    <FilesMatch", s.Root+"/install"), 1)
            }
        }
    }
	if family == distro.Alpine {
		result = strings.ReplaceAll(result, "/run/mpn-apache-"+s.Name+"/", "/run/mpn-apache-"+s.Name+"/runtime/")
		result = strings.Replace(result, "DefaultRuntimeDir /run/mpn-apache-"+s.Name+"\n", "DefaultRuntimeDir /run/mpn-apache-"+s.Name+"/runtime\n", 1)
		result = strings.Replace(result, "ErrorLog syslog:local6", "ErrorLog /run/mpn-apache-"+s.Name+"/runtime/error.log", 1)
		result = strings.Replace(result, `<FilesMatch "\\.php$">`, `<FilesMatch "(?i)\\.php$">`, 1)
	}
	return result, nil
}

// Service runs the master and workers without root, with no supplementary web
// group and no access to other /home directories. PHP-FPM remains a separate
// service, so PHP applications retain their normal network access.
func Service(s site.Site) string {
	return fmt.Sprintf(`[Unit]
Description=Mini Panel isolated Apache for %[1]s
After=%[4]s.service
Wants=%[4]s.service
ConditionPathExists=%[3]s

[Service]
Type=simple
User=%[2]s
Group=%[2]s
RuntimeDirectory=mpn-apache-%[1]s
RuntimeDirectoryMode=0700
ExecStartPre=%[6]s -t -f %[3]s
ExecStart=%[6]s -f %[3]s -DFOREGROUND
ExecStartPost=/usr/bin/curl --silent --show-error --fail --retry 10 --retry-connrefused --retry-delay 1 --max-time 2 -H Host:%[5]s http://%[7]s/__mpn_apache_health
ExecReload=/bin/kill -USR1 $MAINPID
Restart=on-failure
RestartSec=2
PrivateNetwork=yes
PrivateTmp=yes
ProtectSystem=strict
ProtectHome=tmpfs
BindReadOnlyPaths=/home/%[2]s
ReadWritePaths=/run/mpn-apache-%[1]s
NoNewPrivileges=yes
CapabilityBoundingSet=
RestrictSUIDSGID=yes
RestrictAddressFamilies=AF_UNIX AF_INET
ProtectKernelTunables=yes
ProtectKernelModules=yes
ProtectControlGroups=yes
MemoryHigh=64M
MemoryMax=128M
MemorySwapMax=0
TasksMax=64
LimitNOFILE=1024
UMask=0077

[Install]
WantedBy=multi-user.target
`, s.Name, s.User, ConfigPath(s), distro.PHPService(s.PHPVersion), s.Primary(), binary(), endpoint())
}

func Socket(s site.Site) string {
	return fmt.Sprintf(`[Unit]
Description=Mini Panel Apache front socket for %[1]s

[Socket]
ListenStream=%[2]s
SocketUser=root
SocketGroup=%[3]s
SocketMode=0660
DirectoryMode=0755
RemoveOnStop=yes

[Install]
WantedBy=sockets.target
`, s.Name, site.ApacheSocket(s.Name), distro.WebUser())
}

func ProxyService(s site.Site) string {
	return fmt.Sprintf(`[Unit]
Description=Mini Panel Apache front proxy for %[1]s
Requires=%[2]s
After=%[2]s
JoinsNamespaceOf=%[2]s
PartOf=%[2]s

[Service]
ExecStart=/usr/lib/systemd/systemd-socket-proxyd %[4]s
User=%[3]s
Group=%[3]s
PrivateNetwork=yes
PrivateTmp=yes
ProtectHome=yes
ProtectSystem=strict
NoNewPrivileges=yes
CapabilityBoundingSet=
RestrictAddressFamilies=AF_UNIX AF_INET
MemoryMax=16M
TasksMax=8
`, s.Name, Unit(s), distro.WebUser(), endpoint())
}
