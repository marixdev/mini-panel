<p align="center"><img src="logo.svg" alt="Mini Panel" width="72"></p>

<h1 align="center">Mini Panel</h1>

<p align="center">
A lightweight hosting control panel for small VPS, written in Go. One binary, runs well on 1 vCPU / 256 MiB RAM.<br>
<a href="https://mpanel.biz">mpanel.biz</a> · <a href="https://mpanel.biz/install/">Install</a> · <a href="https://github.com/marixdev/mini-panel/releases">Releases</a> · <a href="https://demo.mpanel.biz">Demo</a> · <a href="https://t.me/minipanelbiz">Telegram</a>
</p>

<p align="center"><b>English</b> · <a href="translations/README.vi.md">Tiếng Việt</a> · <a href="translations/README.zh.md">简体中文</a> · <a href="translations/README.ja.md">日本語</a> · <a href="translations/README.ko.md">한국어</a> · <a href="translations/README.de.md">Deutsch</a> · <a href="translations/README.fr.md">Français</a> · <a href="translations/README.es.md">Español</a> · <a href="translations/README.pt.md">Português (Brasil)</a> · <a href="translations/README.id.md">Bahasa Indonesia</a> · <a href="translations/README.ru.md">Русский</a> · <a href="translations/README.tr.md">Türkçe</a> · <a href="translations/README.th.md">ไทย</a> · <a href="translations/README.fil.md">Filipino</a></p>

---

## Install

Log in to the VPS as root and run:

```sh
curl -fsSL https://mpanel.biz/install.sh | sh
```

The installer verifies the minisign signature of SHA256SUMS and the program checksum. PHP, Node.js and databases are optional.

Nginx 1.30.9 on all families. PageSpeed is available on Debian/Ubuntu and EL, and on Alpine amd64/arm64 with the full memory profile (nominal 512 MiB or more); ModSecurity is optional. Keep SELinux enforcing.

When it finishes, open the setup link it prints (`https://<IP>:2610/setup?t=…`) to create the administrator account. The link carries a one-time key and works until the account exists; `mpn web setup-link` prints it again.

Options: `MPN_VERSION=1.0.2` installs a fixed version, `MPN_PANEL_PORT=2610` changes the panel port.

**Operating systems:** Ubuntu 22.04, 24.04, 26.04, Debian 12, 13, and AlmaLinux, Rocky Linux, CentOS Stream 9, 10, on x86_64 or arm64 (aarch64). On the RHEL family SELinux stays on and firewalld is turned off (the panel manages the firewall with nftables).


## 1.5.0 support and limits

- Minimum 256 MiB RAM; 512 MiB recommended. At 256 MiB, static/reverse proxy/PHP and the SQLite CLI are available; database management, heavy services and background applications are hidden. 128 MiB is best effort, unsupported.
- Alpine Linux 3.25 (amd64/arm64) uses OpenRC and native musl packages. HTTPS Panel port 2610 is fixed; websites are public by default (80/443), and SSH/SFTP is separate. MySQL is not available on Alpine; MariaDB, PostgreSQL and Valkey (Redis protocol) are available on the full profile.
- Fixed RAM detection on systemd: per-process memory limits no longer hide features on otherwise sufficiently sized VPSs.
- Nginx 1.30.9 on all families. PageSpeed is available on Debian/Ubuntu and EL, and on Alpine amd64/arm64 with the full memory profile (nominal 512 MiB or more); ModSecurity is optional. Keep SELinux enforcing.
- PHP 5.6, 7.0–7.4, 8.0–8.5 and Node.js 18/20/22/24/26; old versions are for compatibility only. Website Overview → PHP Extensions offers site-specific switches; ionCube is staged where compatible and is off until enabled. Unavailable and compiled-in modules cannot be toggled.
- SQLite is optional and has no daemon. Install SQLite in Services; on the full profile, Websites → Databases can create, delete and manage site-owned files outside the public web root. The native manager edits rows and tables, imports/exports JSON, CSV and literal INSERT SQL (100 rows / 64 KiB per import; paginated export). SQL cannot run arbitrary commands or restore a complete dump. Use signed backups for full database recovery.
- Account settings allows login-only TOTP or protection of selected sensitive actions; users can change the selection later. Delegated roles do not carry over to recreated websites. Raw custom nginx configuration is global-admin-only. Database browser tickets are scoped and expiring.
- Backups include consistent WAL-aware SQLite snapshots; restore is verified and does not replace an existing SQLite ID. On Alpine, the DNS Agent is a separate OpenRC service; authoritative DNS requires TCP and UDP 53.

- Alpine 3.25: install `curl` with `apk add curl` if needed. Websites are public by default on IPv4 and IPv6 (80/443); allow those ports in the provider firewall. The panel port is fixed at 2610. Back up before upgrading; binary rollback is not a full data rollback. Alpine supports uninstalling Mini Panel from the Update page or with `mpn uninstall`, with a website-backup option. Export mail and DNS separately before uninstalling.
- Systemd background services, raw custom vhosts and the systemd log instructions apply to Debian/Ubuntu and EL, not Alpine. On Alpine, use the available website logs. Raw custom vhost editing on supported systems is restricted to global administrators.
- Alpine's full memory profile (nominal 512 MiB or more) supports the WordPress manager and one-click PHP applications on Nginx or Apache hybrid, with native or source-built PHP subject to each application's minimum (WordPress ≥7.4; Laravel/Yii ≥8.2; CodeIgniter/CakePHP ≥8.2; phpBB ≥7.2). PHP 8.1/8.2 use a verified intl add-on when required. Composer applications are recommended to have 1 GiB RAM. Older PHP versions are for compatibility only; the installer does not bypass dependency security checks. SSH/SFTP is enabled separately per site.

[ionCube](https://github.com/marixdev/mini-panel/blob/main/docs/ioncube-compatibility.md)


## Features

- **Websites:** PHP 5.6 and 7.0 to 8.5 (one PHP-FPM pool per site), Node.js 18/20/22/24/26, Python, static sites and reverse proxies. Each site has its own system account, domain, SSH/SFTP, file manager, web terminal, cron, logs and an editable vHost (checked with `nginx -t` before it is loaded).
- **App installer:** WordPress, Laravel, CodeIgniter 4, CakePHP, Yii 2, plus a WordPress manager (updates, plugins, themes).
- **SSL:** Let's Encrypt with a DNS check first and automatic renewal, custom certificates, CSR generation. The panel has its own certificate as well.
- **Databases:** MariaDB or MySQL, one user per database, phpMyAdmin that signs in with a temporary account.
- **Email** (off by default): Postfix, Dovecot, OpenDKIM. Domains, mailboxes and aliases are managed inside each website, with ready MX/SPF/DKIM/DMARC records that can be added straight to Cloudflare. The [mpn-mail](https://github.com/marixdev/mpn-mail) web mail exits when nobody uses it.

  Open **Website → Email**. The new mailbox form starts with a generated password you can replace. To create up to 50 mailboxes at once, upload a UTF-8 CSV, an Excel `.xlsx` workbook, or a UTF-8 TXT file (maximum 256 KiB). CSV and the first worksheet in Excel use `address,password,quota_mb` in that order. TXT uses one address per line. Use full addresses for the website’s mail domain or local names such as `support`. Leave the password blank to generate one. Copy generated passwords from the result before leaving the page.
- **Backups:** nightly, 7 kept, restore from the interface, copied off-site through rclone to Google Drive, S3 (Cloudflare R2, AWS, Wasabi), Backblaze B2, SFTP, WebDAV or FTP. Each MANIFEST is signed with the machine's own key.
- **Security:** an nftables firewall that cannot lock out SSH or the panel port, ModSecurity with OWASP CRS, fail2ban, two-factor sign-in (TOTP), visitors' real addresses behind Cloudflare.
- **Monitoring:** CPU, memory, load, network, disk and service status over 24 hours.
- **Updates:** from **Update** in the main menu or `mpn update -apply`; a release is installed only when its signature matches the key built into the program.
- **Interface** in 14 languages (English, Vietnamese, Simplified Chinese, Japanese, Korean, German, French, Spanish, Brazilian Portuguese, Indonesian, Russian, Turkish, Thai, Filipino), light and dark.

## How it works

- `mpn web` serves the interface as a user without root rights. It listens on the Unix socket `/run/mpn-web/web.sock`, which systemd keeps and only nginx and phpMyAdmin may open, and sits behind nginx with TLS.
- Node.js and Python apps listen on a Unix socket of their own (`/run/mpn-app/<site>/app.sock`, path in `SOCKET` and `PORT`) that only nginx can reach. On the RHEL family they listen on a port of `127.0.0.1`.
- `mpn root` is a helper running as root. It listens on a Unix socket and accepts only a fixed list of operations. Every value is checked again before it becomes a command-line argument, and no shell is involved.
- Passwords, private keys and certificates travel over standard input, never in arguments, logs or the database.
- Every change to the machine is a plan of steps. By default it is only shown, and it runs with `-apply`. If `nginx -t` or a step fails, the old files are restored.
- nginx is pinned at 1.30.9 on every operating system (from nginx.org, held with `apt-mark hold` or `dnf versionlock`), so `apt upgrade` or `dnf upgrade` does not break the modules built for that version ([mpn-packages](https://github.com/marixdev/mpn-packages)). Every download is compared with a SHA-256 written in the source, and Node.js releases must also carry a valid signature of a Node.js releaser.
- The panel's data is in SQLite, `/var/lib/mpn/mpn.db`, mode 0600.

## Companion repositories

The panel downloads these components from their releases and checks the SHA-256 pinned in the source:

| Repository | Used by the panel for | Pinned in |
|---|---|---|
| [marixdev/mpn-mail](https://github.com/marixdev/mpn-mail) | Web mail at `/webmail/` (a customised lilmail) | `internal/mail/webmail.go` |
| [marixdev/mpn-packages](https://github.com/marixdev/mpn-packages) | PageSpeed and ModSecurity modules built for nginx 1.30.9; PHP 5.6 and 7.0 to 7.3 and the OWASP CRS for AlmaLinux, Rocky Linux, CentOS Stream | `internal/installer/nginx.go`, `internal/installer/el.go` |

## Command line

```
mpn version | update | tune | plan | site | db | backup | cron | firewall | security | panel | cloud | app | wp | mail | services | root | web
```

Add `-h` after a subcommand to see its flags. Commands that change the machine only show what they would do unless given `-apply`. Forgot the password: `mpn web passwd`. Lost the authenticator app: `mpn web 2fa-off`.

| What | Where |
|---|---|
| Binary | `/usr/local/bin/mpn`, and `/usr/local/bin/mpn-cloud` (the same program with rclone, for off-site copies) |
| Panel database | `/var/lib/mpn/mpn.db` |
| Certificates of each site | `/etc/mpn/certs/<site>/` |
| nginx logs of each site | `/var/log/mpn/sites/<site>/` |
| Backups | `/var/backups/mpn/<site>/<time>/` |
| Backup signing key | `/etc/mpn/backup.key` |
| Services | `mpn-root`, `mpn-web.socket`, `mpn-web`, `mpn-renew.timer`, `mpn-backup.timer` |

## Building from source

Requires Go 1.27 or newer:

```sh
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -o mpn ./cmd/mpn
```

Run the tests with `go test ./...`; CI runs gofmt, vet, the tests and govulncheck on every push ([ci.yml](.github/workflows/ci.yml)). Releases are built and signed by GitHub Actions when a `v*` tag is pushed ([release.yml](.github/workflows/release.yml)); the release notes come from that version's section of [CHANGELOG.md](CHANGELOG.md). After editing templates in `internal/web`, rebuild the CSS with Tailwind v4: `tailwindcss -i assets/input.css -o assets/app.css --minify`. The CodeMirror editor is built in `tools/editor`.

## Licence

Mini Panel is released under the [GNU General Public License v3.0](LICENSE). Third-party libraries and their licences are listed in [NOTICE](NOTICE).
