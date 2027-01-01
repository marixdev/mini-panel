# Mini Panel 1.5.0 — installation and support

- Minimum 256 MiB RAM; 512 MiB recommended. At 256 MiB, static/reverse proxy/PHP and the SQLite CLI are available; database management, heavy services and background applications are hidden. 128 MiB is best effort, unsupported.
- Alpine Linux 3.25 (amd64/arm64) uses OpenRC and native musl packages. HTTPS Panel port 2610 is fixed; websites are public by default (80/443), and SSH/SFTP is separate. MySQL is not available on Alpine; MariaDB, PostgreSQL and Valkey (Redis protocol) are available on the full profile.
- Fixed RAM detection on systemd: per-process memory limits no longer hide features on otherwise sufficiently sized VPSs.
- Nginx 1.30.9 on all families. PageSpeed is available on Debian/Ubuntu and EL, and on Alpine amd64/arm64 with the full memory profile (nominal 512 MiB or more); ModSecurity is optional. Keep SELinux enforcing.
- PHP 5.6, 7.0–7.4, 8.0–8.5 and Node.js 18/20/22/24/26; old versions are for compatibility only. Website Overview → PHP Extensions offers site-specific switches; ionCube is staged where compatible and is off until enabled. Unavailable and compiled-in modules cannot be toggled.
- SQLite is optional and has no daemon. Install SQLite in Services; on the full profile, Websites → Databases can create, delete and manage site-owned files outside the public web root. The native manager edits rows and tables, imports/exports JSON, CSV and literal INSERT SQL (100 rows / 64 KiB per import; paginated export). SQL cannot run arbitrary commands or restore a complete dump. Use signed backups for full database recovery.
- Account settings allows login-only TOTP or protection of selected sensitive actions; users can change the selection later. Delegated roles do not carry over to recreated websites. Raw custom nginx configuration is global-admin-only. Database browser tickets are scoped and expiring.
- Backups include consistent WAL-aware SQLite snapshots; restore is verified and does not replace an existing SQLite ID. On Alpine, the DNS Agent is a separate OpenRC service; authoritative DNS requires TCP and UDP 53.

## Installation

Use the signed one-command installer from https://mpanel.biz/install/ on a fresh supported OS. Alpine 3.25 requires OpenRC and uses the fixed port 2610. Run `apk add curl` first if curl is absent. The installer checks the minisign signature and binary checksum before calling the native Alpine installer. Do not use unsigned RC artifacts. Existing stable installations use the signed updater, not the fresh install path. For preview builds keep a backup and do not assume a safe in-place migration.

## Known limitations

- Alpine 3.25: install `curl` with `apk add curl` if needed. Websites are public by default on IPv4 and IPv6 (80/443); allow those ports in the provider firewall. The panel port is fixed at 2610. Back up before upgrading; binary rollback is not a full data rollback. Alpine supports uninstalling Mini Panel from the Update page or with `mpn uninstall`, with a website-backup option. Export mail and DNS separately before uninstalling.
- Systemd background services, raw custom vhosts and the systemd log instructions apply to Debian/Ubuntu and EL, not Alpine. On Alpine, use the available website logs. Raw custom vhost editing on supported systems is restricted to global administrators.
- Alpine's full memory profile (nominal 512 MiB or more) supports the WordPress manager and one-click PHP applications on Nginx or Apache hybrid, with native or source-built PHP subject to each application's minimum (WordPress ≥7.4; Laravel/Yii ≥8.2; CodeIgniter/CakePHP ≥8.2; phpBB ≥7.2). PHP 8.1/8.2 use a verified intl add-on when required. Composer applications are recommended to have 1 GiB RAM. Older PHP versions are for compatibility only; the installer does not bypass dependency security checks. SSH/SFTP is enabled separately per site.

- No upstream MySQL package on Alpine. PageSpeed is optional and disabled on the low-memory profiles. Legacy PHP and Node versions are compatibility-only. Do not bypass unavailable features or disable SELinux.
- Resource tiers are not aggregate memory caps. Enable only required services.
- Provider firewalls are separate. Open only the public website, DNS, SSH and mail ports needed for the selected services.
- CSV/SQL is bounded data transfer. A complete SQLite restore uses signed backups.
- Back up before updates. Binary rollback is not a guarantee of rolling back database schemas, packages, or external services.

See [low memory profiles](low-memory-profiles.md), [ionCube](ioncube-compatibility.md), [SQLite manager](experimental/sqlite-manager-ui.md), [Alpine Node.js](alpine-node.md) and the engineering [release gate](experimental/release-150-gate.md).
