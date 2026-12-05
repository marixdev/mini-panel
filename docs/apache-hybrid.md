# Isolated Apache hybrid (experimental)

Nginx remains the default and the public TLS/ACME front end. Only PHP sites may opt into Apache. Apache hybrid is available on Debian/Ubuntu and EL9/EL10 with systemd network namespaces and cgroup v2.

## Architecture

Each website has its own non-root Apache master/workers, running as the website account, inside a private network namespace. Apache listens on 127.0.0.1 inside that namespace, on port 8081 on Debian/Ubuntu and 8443 on EL9/EL10. A socket-activated systemd-socket-proxyd joins that namespace and forwards the root-owned front socket `/run/mpn-apache-front/<site>.sock`. Only root and the nginx group can open that socket. There is no shared authentication header or shared Apache process between sites.

Apache sees only its own home under `/home`, read-only. Its PHP-FPM pool runs separately as the website account and retains the application's normal networking and write access. In Apache mode, PHP-FPM listens on `/run/php/<site>.apache.sock`, owned by the site account with mode 0600. The separate path lets PHP-FPM create a socket with the correct permissions when the backend changes. Apache does not join the nginx group. These boundaries must be tested on every supported platform; .htaccess directive filtering alone is not a security sandbox.

## Use

Install the PHP version normally, create a PHP site, then select **Apache hybrid** in the website's PHP settings. The control uses the same checked root-helper operation as the CLI:

```sh
mpn site set -name example -php-backend apache       # inspect plan
mpn site set -name example -php-backend apache -apply
mpn site set -name example -php-backend nginx -apply
```

The **Services → Apache hybrid** section shows the status of each site's Apache backend and its front socket, with a link to the site's settings.

Creation via CLI also accepts `site add -php-backend apache`; `site apply` provisions the stored backend. Existing sites keep Nginx. A custom nginx vhost must be reset before opting into Apache, and custom vhosts are refused while Apache is selected. Switching back to Nginx does not translate `.htaccess`: first ensure equivalent nginx rules exist for the application and protected paths.

Debian/Ubuntu uses `apache2-bin`, `apache2-data` and `media-types`. EL9/EL10 uses `httpd-core` and `mailcap`. Mini Panel starts its per-site units separately from the distro Apache service. On SELinux-enabled hosts, a dedicated policy domain allows nginx to connect to the per-site socket proxy. Per-site units are named `mpn-apache-<site>.service`, `mpn-apache-front-<site>.socket` and `mpn-apache-front-<site>.service`. Apache diagnostics go to its systemd journal:

```sh
journalctl -u mpn-apache-example.service -n 100 --no-pager
```

Nginx access/error logs keep their existing paths. Application-specific nginx routing (including phpBB rewrites) is replaced by Apache routing for this mode; the application must supply the appropriate .htaccess. ACME and explicitly generated webmail paths remain handled by nginx. Dotfile denial remains enforced at the front end.

## Compatibility and resource limits

This is a restricted .htaccess implementation, not full cPanel compatibility. Rewrite, redirects, selected response headers, expiration, DirectoryIndex, ErrorDocument and Apache 2.4 Require rules are enabled, with common IfModule/Files/authorization containers. RequestHeader, arbitrary SetHandler, module loading, CGI, directory listing and mod_php are not enabled. Rewrite flags can influence handlers/proxying; OS boundaries remain necessary. PHP settings belong in the panel or supported .user.ini files; php_value/php_flag in old .htaccess files may cause HTTP 500.

Every Apache service currently has MemoryHigh=64M, MemoryMax=128M, no swap, eight request threads and a task limit. Its proxy has a separate 16M cap. These are caps, **not measured idle usage**. PHP-FPM, nginx, databases and background services use separate memory. These caps do not promise the entire server will avoid OOM. A growing number of Apache sites adds services and memory; Nginx is recommended when .htaccess is unnecessary.

## Lifecycle and recovery

Backend configuration is tested in the service before startup, with an internal health request before nginx changes. Changes are stored only after apply succeeds. The CLI attempts to reapply the previously stored runtime state when an Apache-related settings change fails; recovery errors are reported explicitly. Package installation is not rolled back. This is not a cross-process atomic transaction, and brief disruption during a backend change remains possible. Application .htaccess errors still need real requests and log inspection.

Switching to Nginx or removing the site stops/disables that site's Apache units without touching another site's backend. Configurations are retained on a backend switch for diagnosis; site removal deletes its generated Apache configuration and unit files. Complete Mini Panel uninstall already stops its `mpn-*` units. Apache package dependencies are not automatically purged because they may be used independently.

Apache-created backups contain a signed `php_backend=apache` manifest entry. Old Mini Panel parsers reject this unknown entry. Current restore refuses to restore those files into a Nginx-only target: enable Apache first. This prevents silent loss of .htaccess protection. Older backups without the entry retain the existing restore behavior.

## Validation scope

Unit/integration tests cover persistence, validation, nginx routing, privilege boundaries in generated units, backup compatibility and lifecycle order. `scripts/apache-vm-test.py` is a destructive fresh-test-VM-only runtime check. It exercises two-site isolation, rewrite, authorization, PHP routing, headers, switching and backup behavior; records cgroup memory; and supports post-reboot verification. A passing disposable VM check is not an independent security audit or proof of compatibility with every application/distro.
