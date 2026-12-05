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

// Config uses a closed module list, not the distro's conf-enabled directory.
// Applications cannot load modules, select another account or change Listen.
func Config(s site.Site) (string, error) {
	if err := s.Validate(); err != nil {
		return "", err
	}
	if !s.Apache() {
		return "", fmt.Errorf("Apache requires a PHP site with backend apache")
	}
	var b strings.Builder
	fmt.Fprintf(&b, "ServerRoot /etc/mpn-apache\nServerName %s\nListen 127.0.0.1:8081\nPidFile /run/mpn-apache-%s/httpd.pid\nDefaultRuntimeDir /run/mpn-apache-%s\n", s.Primary(), s.Name, s.Name)
	for _, m := range []string{"mpm_event", "authz_core", "authz_host", "dir", "mime", "alias", "rewrite", "headers", "expires", "setenvif", "remoteip", "proxy", "proxy_fcgi"} {
		fmt.Fprintf(&b, "LoadModule %s_module /usr/lib/apache2/modules/mod_%s.so\n", m, m)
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
<VirtualHost 127.0.0.1:8081>
    ServerName default.invalid
    <Location />
        Require all denied
    </Location>
</VirtualHost>
<VirtualHost 127.0.0.1:8081>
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
`, s.User, s.RequestSeconds(), s.Primary(), strings.Join(s.Hostnames, " "), s.Root, site.ApachePHPSocket(s.Name))
	return b.String(), nil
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
ExecStartPre=/usr/sbin/apache2 -t -f %[3]s
ExecStart=/usr/sbin/apache2 -f %[3]s -DFOREGROUND
ExecStartPost=/usr/bin/curl --silent --show-error --fail --retry 10 --retry-connrefused --retry-delay 1 --max-time 2 -H Host:%[5]s http://127.0.0.1:8081/__mpn_apache_health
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
`, s.Name, s.User, ConfigPath(s), distro.PHPService(s.PHPVersion), s.Primary())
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
ExecStart=/usr/lib/systemd/systemd-socket-proxyd 127.0.0.1:8081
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
`, s.Name, Unit(s), distro.WebUser())
}
