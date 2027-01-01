# Changelog

All notable changes to Mini Panel are recorded here. Version numbers follow [Semantic Versioning](https://semver.org/).

Translations: **English** · [Tiếng Việt](translations/CHANGELOG.vi.md) · [简体中文](translations/CHANGELOG.zh.md) · [日本語](translations/CHANGELOG.ja.md) · [한국어](translations/CHANGELOG.ko.md) · [Deutsch](translations/CHANGELOG.de.md) · [Français](translations/CHANGELOG.fr.md) · [Español](translations/CHANGELOG.es.md) · [Português (Brasil)](translations/CHANGELOG.pt.md) · [Bahasa Indonesia](translations/CHANGELOG.id.md) · [Русский](translations/CHANGELOG.ru.md) · [Türkçe](translations/CHANGELOG.tr.md) · [ไทย](translations/CHANGELOG.th.md) · [Filipino](translations/CHANGELOG.fil.md)

## [Unreleased]

## [1.5.0] - 2027-01-01

- Minimum 256 MiB RAM; 512 MiB recommended. At 256 MiB, static/reverse proxy/PHP and the SQLite CLI are available; database management, heavy services and background applications are hidden. 128 MiB is best effort, unsupported.
- Alpine Linux 3.25 (amd64/arm64) uses OpenRC and native musl packages. HTTPS Panel port 2610 is fixed; websites are public by default (80/443), and SSH/SFTP is separate. MySQL is not available on Alpine; MariaDB, PostgreSQL and Valkey (Redis protocol) are available on the full profile.
- Fixed RAM detection on systemd: per-process memory limits no longer hide features on otherwise sufficiently sized VPSs.
- Nginx 1.30.9 on all families. PageSpeed is available on Debian/Ubuntu and EL, and on Alpine amd64/arm64 with the full memory profile (nominal 512 MiB or more); ModSecurity with OWASP CRS is available on all three OS families. On Alpine's full memory profile it installs the verified native module automatically when Detection or Blocking is selected, and stays unloaded when off. Keep SELinux enforcing.
- PHP 5.6, 7.0–7.4, 8.0–8.5 and Node.js 18/20/22/24/26; old versions are for compatibility only. Website Overview → PHP Extensions offers site-specific switches; ionCube is staged where compatible and is off until enabled. Unavailable and compiled-in modules cannot be toggled.
- SQLite is optional and has no daemon. Install SQLite in Services; on the full profile, Websites → Databases can create, delete and manage site-owned files outside the public web root. The native manager edits rows and tables, imports/exports JSON, CSV and literal INSERT SQL (100 rows / 64 KiB per import; paginated export). SQL cannot run arbitrary commands or restore a complete dump. Use signed backups for full database recovery.
- Account settings allows login-only TOTP or protection of selected sensitive actions; users can change the selection later. Delegated roles do not carry over to recreated websites. Raw custom nginx configuration is global-admin-only. Database browser tickets are scoped and expiring.
- Backups include consistent WAL-aware SQLite snapshots; restore is verified and does not replace an existing SQLite ID. On Alpine, the DNS Agent is a separate OpenRC service; authoritative DNS requires TCP and UDP 53.

- Alpine 3.25: install `curl` with `apk add curl` if needed. Websites are public by default on IPv4 and IPv6 (80/443); allow those ports in the provider firewall. The panel port is fixed at 2610. Back up before upgrading; binary rollback is not a full data rollback. Alpine supports uninstalling Mini Panel from the Update page or with `mpn uninstall`, with a website-backup option. Export mail and DNS separately before uninstalling.
- Systemd background services, raw custom vhosts and the systemd log instructions apply to Debian/Ubuntu and EL, not Alpine. On Alpine, use the available website logs. Raw custom vhost editing on supported systems is restricted to global administrators.
- Alpine's full memory profile (nominal 512 MiB or more) supports the WordPress manager and one-click PHP applications on Nginx or Apache hybrid, with native or source-built PHP subject to each application's minimum (WordPress ≥7.4; Laravel/Yii ≥8.2; CodeIgniter/CakePHP ≥8.2; phpBB ≥7.2). PHP 8.1/8.2 use a verified intl add-on when required. Composer applications are recommended to have 1 GiB RAM. Older PHP versions are for compatibility only; the installer does not bypass dependency security checks. SSH/SFTP is enabled separately per site.

[ionCube](https://github.com/marixdev/mini-panel/blob/main/docs/ioncube-compatibility.md)

## [1.4.1] - 2026-12-27

### Added

- Added automatic BIND9 installation and primary Local DNS support on AlmaLinux, Rocky Linux, CentOS Stream and RHEL. The service uses native RPM packages and SELinux labels, while existing Debian and Ubuntu configurations remain unchanged.

### Fixed

- Fixed BIND zone-file permissions when the panel runs with a restrictive umask, including after DNS Agent enrollment.

## [1.4.0] - 2026-12-23

### Added

- Add optional authoritative BIND9 DNS with primary and secondary zones. The DNS menu keeps Cloudflare and Local DNS in separate tabs. A separate DNS agent supports Debian and RHEL-family secondary servers without the web panel.
- Install and enroll secondary DNS agents from the panel over SSH with host fingerprint confirmation and live progress. Check secondary synchronization by comparing the authoritative SOA serials.
- Improve Local DNS zone lists and record management on mobile.

## [1.3.9] - 2026-12-20

### Added

- Administrators can change an existing website between any supported type from Overview. Mini Panel keeps the site account and data and restores the previous configuration if the conversion fails.

## [1.3.8] - 2026-12-14

### Added

- Add a Go / Linux binary website type with a systemd service and an nginx reverse proxy.

### Security

- Update Go and runtime dependencies to patched releases.

## [1.3.7] - 2026-12-12

### Fixed

- Translate Cloudflare DNS setup and Website Speed Test across all panel languages.

## [1.3.6] - 2026-12-11

### Added

- Add saved commands and administrator-only command history to the website Terminal. History is retained for up to 72 hours.
- Add shared Cloudflare DNS management, domain registration lookups, and domain expiry warnings in the panel and over Telegram.
- Add Website Speed Test with server timings, optional CheckHost and Google PageSpeed Insights, and CSV and HTML exports.

### Fixed

- Show all Lighthouse scores correctly, including zero, and align the speed test and command history pages with the Mini Panel interface.

## [1.3.5] - 2026-12-10

### Added

- Introduce the V2 panel interface with responsive navigation, a fixed header and footer, keyboard shortcuts, and service and distribution logos.
- Show recent Activity entries in the header notification menu.
- Add panel hostnames for Cloudflare Tunnel and reverse proxies independently of certificate installation.
- Offer Cloudflare DNS-01 for panel certificate issuance and renewal, with opt-in restoration of visitor IP addresses for trusted Cloudflare and loopback connections.

### Fixed

- Clarify the custom certificate option for Cloudflare Origin CA and private CA chains.
- Keep website management and database installation controls accessible on mobile.

## [1.3.4] - 2026-12-08

### Fixed

- Fix HTTPS certificate setup when nginx loads the mail autoconfiguration route for the primary hostname or its www alias.
- Use a per-server HTTP/2 directive and consistent TLS listener options in generated nginx configuration.

## [1.3.3] - 2026-12-07

### Added

- Offer 14 interface languages in Mini Panel and Webmail.
- Add an HTTPS discovery endpoint for MPN Mail on Android and link to the latest Android APK from the Webmail section.

### Updated

- Bundle Webmail 1.0.6 with six additional interface languages.

### Changed

- The Email page gives MPN Mail for Android its own section, above Webmail, with a download button, a QR code for phones and the setup steps.
- The README and this changelog are available in all 14 interface languages. Translations are in the `translations/` folder.
- The Update page shows release notes in the panel's language, falling back to English.

## [1.3.2] - 2026-12-07

### Fixed

- Fix unresponsive controls and uneven touch targets in the mobile Webmail composer, and refresh the language selector.
- Mail DNS guidance includes the server's single public IPv4 address in the sender domain's SPF record and provides an SPF record for a separate SMTP HELO name.
- Webmail closes the composer after sending, keeps the draft if sending fails, and opens Sent and other folders at their own URLs.

### Added

- Webmail has a refreshed sign-in page, inbox and composer.
- Choose Vietnamese, English or Simplified Chinese from the Webmail sign-in screen or mailbox.
- The Webmail sign-in footer displays the Mini Panel copyright.

## [1.3.1] - 2026-12-06

### Added

- A Deployment tab for static HTTPS sites on Debian and Ubuntu. Upload a verified ZIP from CI with a per-site token, switch live builds atomically, and roll back to the previous build.
- A PM2 tab for discovering and managing existing Node.js processes owned by the website account.
- Fixed enabling per-site webmail on Apache hybrid sites by reloading only Nginx.
- Mailbox creation suggests a strong password. Import up to 50 mailboxes at a time from CSV, Excel XLSX or plain-text address lists.
- Fixed the mobile mailbox creation layout and removed the duplicated MB unit from the quota label.
- Static Deployment also supports EL9 and EL10. Upload, HTTPS delivery, rollback, and service restart were verified on AlmaLinux 9 and 10 with SELinux Enforcing.

## [1.3.0] - 2026-12-06

### Fixed

- Fixed Let’s Encrypt HTTP-01 returning 403 when the Nginx worker could not traverse the panel state directory. This applies to Nginx and Apache hybrid websites and repairs affected installations on the next certificate request or renewal.

## [1.2.9] - 2026-12-06

### Added

- **30-day server monitoring history.** The monitoring charts now offer 1 hour, 6 hours, 24 hours, 7 days and 30 days. Samples are collected every 30 seconds; the latest 24 hours keep full detail, while older history is stored as 5-minute averages to limit disk use.

### Changed

- **Chinese welcome page.** The redesigned welcome page now supports Simplified Chinese, including browser-language detection and the language switcher.

- **New welcome page.** Every new website gets a redesigned welcome page in Vietnamese and English that shows the file serving it, the runtime version and next steps for that type of website.
- **Node.js and Python websites get their welcome page as real code.** The start file is now a readable `.js`/`.cjs`/`.mjs` (ES module for `.mjs`) or `.py` server with the page inside it, instead of an HTML page packed into one line. This also fixes the literal `{{FILE}}` that showed on the old Node.js page.

### Fixed

- **Install on Ubuntu 26.04 with older CPUs.** nginx.org builds its Ubuntu 26.04 nginx for x86-64-v3, so on a VPS whose CPU has no AVX2 the install stopped at `nginx: CPU ISA level is lower than required`. On such a CPU the installer now uses the Ubuntu 24.04 build of the same nginx 1.30.7, which runs on any x86-64 CPU and loads the same PageSpeed and ModSecurity modules.

## [1.2.8] - 2026-12-06

### Added

- **Apache hybrid for PHP websites.** Choose the PHP web server in each website's settings. Apache supports a restricted set of `.htaccess` rules and runs per site with its own PHP-FPM socket and private network namespace. Nginx still handles public requests, TLS and ACME. Apache hybrid supports Debian/Ubuntu and EL9/EL10, with SELinux Enforcing verified on AlmaLinux 9 and 10.
- **Apache status in Services.** See each Apache website's backend and front socket status and open its settings from the list.

### Fixed

- The website overview checks the correct PHP-FPM socket for Apache and reports the state of the Apache service and front socket.
- Backend switches use separate PHP-FPM sockets to keep permissions correct when switching between Apache and nginx. Backups record when the site requires Apache.

## [1.2.7] - 2026-12-05

### Added

- **Malware scan (YARA).** A new section on the Security page looks through the PHP and JavaScript files of every website for the shapes of webshells and backdoors (eval of decoded payloads, commands taken from the request, known webshells, shells and miners in Node.js). It installs `yara` when turned on, scans every night at the lowest priority (a quarter of one core, idle disk), skips `node_modules`, `vendor` and files over 2 MB, and reads again only files that are new or changed. It only reports: nothing is deleted or changed, and a finding can be set aside. `mpn scan status|enable|disable|run|ignore` does the same from SSH.
- **PostgreSQL.** The Services page installs PostgreSQL from the PGDG repositories in the major version you choose, beside MariaDB or MySQL. A new database says which server it lives on; this cannot be changed later. The server listens on the loopback addresses only and takes SCRAM passwords. Backups dump and restore PostgreSQL databases with `pg_dump` and `psql`.
- **Adminer for PostgreSQL.** The Adminer button on a website's Databases tab opens Adminer 6.3.2 signed in with a temporary role for that one database, which expires after 30 minutes or at sign-out. Adminer's own login form is off. It uses the Mini Panel theme, also used for phpMyAdmin (which gets it with a light and dark switch too), with the Mini Panel mark and a light and dark switch.
- **phpMyAdmin in the Harbor theme.** phpMyAdmin has a new look made for the panel (Harbor: blue and ink with an orange accent, a dark side tree, flat tables and forms, Lucide icons, Geist type served by the panel itself) with a light and dark switch at the top right, which remembers the choice in the browser. phpMyAdmin has no remove button: it goes with the database server. `mpn panel migrate` also writes the theme again when the panel is already up to date. `mpn panel migrate` installs it on existing servers.
- **Redis and Memcached per website.** The Services page installs the programs; each website turns on its own server on its Overview tab, run as the website's account on a socket only that website can open, with the memory you choose (16 to 2048 MB). The memory counts against the share of background services.
- **Uninstall.** Settings and `mpn uninstall -mode backup|all` remove the panel and everything it installed. In backup mode every website is backed up to `/root/mpn-backups-<time>` first, and a failed backup stops the uninstall before anything is deleted.

### Changed

- PHP 7.3 and older can be installed on a machine with MySQL 8. The install turns on the old password plugin of MySQL (in `99-mpn_legacy.cnf`) and restarts MySQL; if MySQL does not start with it, the file is taken away and MySQL is started again. Database users made before that keep the stronger login: set their password again on the Databases tab (or `mpn db passwd`), which moves them to the old plugin. The Services page says so above the PHP versions.
- From a tablet up, the main menu wraps to a second row instead of hiding links past the right edge.
- From a tablet up, the footer stays at the bottom of the screen while the page scrolls, as the header stays at the top. The new-release notice sits above it.

## [1.2.6] - 2026-12-01

### Added

- **Sign in to storage through the browser.** Dropbox, OneDrive, Box, pCloud, Google Drive (rclone token) and the other storage that signs in through a browser no longer need `rclone authorize` on your own computer. The Backups tab shows a sign-in link; after you allow access, paste the address (or the code) the storage gives back and the panel connects and tests it. "Use your own app" takes your own client ID and secret, which is better than the app every rclone user shares. A token made with `rclone authorize` can still be pasted. A sign-in left half-done can be cancelled and expires by itself.
- **Backups kept on this server.** With off-site copying on, the Backups tab has a second number, *Kept on this server*, from 0 to the number kept in the storage. Backups beyond it are deleted from the server once the copy of each one in the storage is checked in full; one that cannot be checked stays. Saving the number starts a copy at once, so the older backups go within minutes and not at the next night. `mpn backup local -site NAME -n 2 -apply` does the same over SSH.
- **Memory share of background services.** All background services of all websites together may use at most 40% of the server's memory (`mpn bg limit -percent 10..90` changes it), so the database and the websites keep the rest. A service without a limit of its own gets a quarter of that share, and the Background tab shows it as "(default)".

### Changed

- The installer at `mpanel.biz/install.sh` trusts `SHA256SUMS` only after its minisign signature is checked with the release key, with `openssl` and nothing downloaded. A missing or wrong signature stops the install and nothing is installed; there is no fallback to the checksum alone.
- The Backups tab shows the two numbers as rows with the field and the Save button on the right.

### Upgrade notes

- Existing background services keep their unit files until they are written again. Run `mpn bg sync -all` once after updating (or change a service in the Background tab) so that those without a limit get the default of the share above.

## [1.2.5] - 2026-11-27

### Added

- **Site users.** The administrator can make accounts that reach only chosen websites, each with a role: *view* sees a website's pages, files, backups and activity; *manage* also changes files, databases, cron jobs, background services, WordPress and email; *full* also changes SSL, the vhost, SSH and the terminal, and restores backups. Users and access (`/users`) creates them, sets their websites and roles, resets a password, disables, removes or turns off 2FA. Pages and buttons a user cannot use are hidden, and the panel refuses the request anyway. A site user has their own 2FA and changes their own password in Settings; the server's settings stay the administrator's. phpMyAdmin is open to a site user only when the administrator allows it and the user can manage the website that owns the database; a phpMyAdmin window already open keeps working until its temporary database user expires, 30 minutes after it was opened. Activity shows a site user only the events of their websites. `mpn web user-off NAME` disables one from SSH.
- **Background services.** A PHP, Node.js or Python website can run up to 10 long-running commands of its own, such as a queue worker or a bot, as systemd services under the site's account (Background tab, or `mpn bg`). Each can be turned on and off, restarted and given a memory limit, and the tab shows whether it is running. They are written again when the site's PHP, Node.js or Python version changes, and removed with the site. `mpn bg sync -site NAME` (or `-all`) writes every service again from the database and removes what is left over.
- **Rescue menu.** `sudo mpn` at a terminal shows the commands for getting back in: reset the admin password, turn off 2FA, disable a site user, make a new setup link, turn off the panel's certificate, show or cancel a port change, unban an address, turn the firewall off, and restart the panel. Each asks before it changes anything and prints the command it runs. In a script or a pipe, `mpn` prints its usage as before.

## [1.2.4] - 2026-11-25

### Added

- **Update notices.** The panel looks for a new release by itself, 30 seconds after it starts and then every 6 hours, and keeps what it found across restarts. When one exists, the Update page shows the changelog of every release after the one that runs, in the panel's language, with a button that installs it; every other page shows a notice in the lower right corner that leads there. Once the program runs the release, the notice goes away. The × on the notice hides it in that browser until the next release. "Check now" asks GitHub at once.
- **PHP 5.6**, for old sites that cannot move yet. On Debian and Ubuntu it comes from Sury (`php5.6-*`, which Sury still patches); on AlmaLinux, Rocky Linux and CentOS Stream 9 and 10 from [mpn-packages](https://github.com/marixdev/mpn-packages/releases/tag/el-r3), built with OpenSSL 1.0.2u linked in privately. It has mysqli, PDO and the old `mysql_*` functions, opcache, gd, curl, mbstring, xml and zip. PHP itself has made no security fix for 5.6 since January 2019: use it only for a site that cannot run on 7.4 or newer.
- **Database remote access.** A database can be reached from chosen addresses on port 3306 (Databases › Remote access). The server listens on every address only while some database allows one; the firewall opens 3306 to those addresses alone, and the user made for them has the rights on that database only. Changing the password changes it for every address. `mpn db remote` does the same from SSH.
- **Database server settings.** Services › Database › Settings changes `max_connections`, the buffer pool, the packet size, timeouts and a few other values, each within a checked range. The server is restarted with the new file; when it does not start, the previous file is put back and the server started with it.
- **SSL through Cloudflare DNS.** A site behind the Cloudflare proxy (orange cloud), or a name that does not point here yet, can get its certificate with a TXT record: give an API token with Zone:Read and DNS:Edit on the SSL tab. The token is kept for the renewals, readable by root only.
- **Remember this browser.** The sign-in page can keep a browser signed in for 30 days. Sign-ins now outlive a restart or an update of the panel. Settings shows how many browsers are signed in and signs out all the others; a new password signs out every browser, `mpn web passwd` included.
- **Number of backups kept.** The Backups tab of a website sets how many backups are kept, from 1 to 365 (7 until it is changed). The nightly backup, a backup made by hand and the copy to the storage all keep that many; a smaller number deletes the older backups of the site at once. `mpn backup keep -site NAME -n 3 -apply` does the same over SSH.

### Fixed

- The install stopped at the swap step with "fallocate failed: Text file busy" on machines whose provider made a `/swapfile` and already uses it. The swap already there is now kept, and what is missing goes into a file of its own, `/swapfile-mpn`. On a filesystem without fallocate the file is written with dd.
- Renewing a certificate failed for a site behind Cloudflare in "Full" mode with "Always use HTTPS": the authority follows the redirect to https, where the site sent every path, the challenge included, elsewhere. The https server now answers `/.well-known/acme-challenge/` itself, and the check before a request follows redirects on the same name as Let's Encrypt does.
- The phpBB installer broke at the end with "The ../styles/prosilver/template directory does not exist": the panel removed `/install/` as soon as an administrator existed, while the installer was still running from it. It now waits until the installer has finished.
- In the file editor, Ctrl+A outside the text and copying from a menu took only the lines on screen. They now take the whole file.

### Upgrade notes

- The first look for a release is made 30 seconds after the panel starts; until then the Update page says it has not looked yet.

## [1.2.3] - 2026-11-22

### Added

- **Activity log.** A new Activity page records what was done through the panel: sign-ins, websites, files, databases, SSL, backups, the firewall and security, with the time, the address, the website and whether it worked. Each website has an Activity tab of its own. Filters by website, kind, address and dates; CSV export of up to 1000 lines. Entries are kept for 90 days and are written by the root helper only, so they cannot be changed or deleted through the panel. Passwords, keys, certificates, file contents and what is typed in the terminal are never written. See [Activity log](https://mpanel.biz/activity/).
- **Telegram alerts.** The new Telegram page sends a message when a service stops, a website stops answering, CPU, memory or disk stays above a limit, someone signs in from a new address, fail2ban bans an address, a backup fails, a certificate is about to expire or a change marked Important is made in the activity log. One panel is the hub and holds the bot; other servers pair with it by a one-time code and report every minute, and a server that goes quiet for 3 minutes is reported. The alerts run in their own service, `mpn-notify`, so they go on while the panel restarts or updates. See [Telegram alerts](https://mpanel.biz/notify/).
- **Service ports.** A new card on the Firewall page moves SSH, the panel, phpMyAdmin or the web mail to another port. SSH and the panel change in two steps: the new port opens next to the old one, and the old one closes only after you confirm the new one works; with no confirmation, the old port alone is restored after 10 minutes. The firewall rules and the fail2ban jails follow the change. `mpn port status|set|finish|cancel` does the same from SSH. See [Firewall › Service ports](https://mpanel.biz/firewall/#service-ports).
- **phpBB.** phpBB 3.3.19 can be chosen as the code of a new PHP website. The panel downloads the official package, checks its SHA-256, creates the database and writes an nginx configuration made for phpBB (`app.php` routes, PATH_INFO, internal folders refused). You finish in phpBB's own installer at `/install/` with the database details the result page shows. Once an administrator exists, the panel closes `/install/` and removes the folder within a minute.

### Fixed

- The terminal and the file manager of every website failed on a server whose SSH listens on a port other than 22, as some providers set it. The panel always dialled `127.0.0.1:22`. It now asks the root helper which port sshd listens on, keeps the answer for a minute, and asks again when a connection is refused, so a port changed later is found without a restart.
- On Ubuntu 24.04 and newer, where sshd is started by `ssh.socket` only when a connection comes in, the firewall could not read the SSH port and kept port 22 open instead of the real one, which locked SSH out on a server whose SSH is not on port 22. The panel now reads the port from `ssh.socket` too, and only while it runs: systemd also prints the addresses of a socket that is off, so on Debian the old port (22) stayed listed and open next to the new one after a change.
- On AlmaLinux, Rocky Linux and CentOS Stream, the SELinux step labelled port 2612 for the web mail whatever the panel's port was. With a panel port other than 2610, nginx could not listen on the web mail's port. The label now follows the panel's port, and turning the web mail on labels its port again.

### Changed

- Ubuntu 26.04 now takes nginx 1.30.7 from nginx.org, like every other supported system, with the PageSpeed and ModSecurity modules of [mpn-packages](https://github.com/marixdev/mpn-packages/releases/tag/nginx-1.30.7-r2). It used to keep Ubuntu's nginx 1.28.3, which the panel holds with `apt-mark hold`; a held package gets no security updates, so a machine installed before 18 November stayed without the fix for CVE-2026-123007.

### Upgrade notes

- On Ubuntu 26.04, `mpn update` replaces Ubuntu's nginx, `nginx-module-pagespeed` (We-Amp) and `libnginx-mod-http-modsecurity` with nginx 1.30.7 from nginx.org and the modules built for it, in one apt run. The panel's sites and settings in `/etc/nginx` stay. If the new nginx fails `nginx -t`, the old packages and apt files are put back and the update stops; the files before the change are in `/var/backups/mpn-nginx-upgrade/old`.

## [1.2.2] - 2026-11-19

### Security

- nginx moves from 1.28.3 to 1.30.7, which fixes the nginx advisories of 18 November 2026, among them CVE-2026-123007 (memory corruption in HTTP/2 flow control, reachable without signing in on every site with HTTP/2) and CVE-2026-118899. The 1.28 branch gets no fix. The PageSpeed and ModSecurity modules are built again for 1.30.7 ([nginx-1.30.7-r1](https://github.com/marixdev/mpn-packages/releases/tag/nginx-1.30.7-r1), [el-r2](https://github.com/marixdev/mpn-packages/releases/tag/el-r2)) and checked by SHA-256 as before.

### Fixed

- `mpn update` put the previous version back on a machine where the admin account had not been made yet, because `/login` sends the browser to `/setup` there and the check took that for the panel not answering. The fix works for updates from 1.2.2 on.
- The panel's own font (JetBrains Mono) was refused by the content security policy on every page.

### Upgrade notes

- `mpn update` (and the Update page) moves nginx of a machine installed by an earlier version to 1.30.7, together with the modules it loads. The old configuration and modules are kept in `/var/backups/mpn-nginx-upgrade/old`. If the new nginx fails `nginx -t`, the old package, modules and pin are put back and the update stops. Ubuntu 26.04 keeps the nginx of the distribution.

## [1.2.1] - 2026-11-18

### Fixed

- The panel's pages were slower in 1.2.0, because rclone made the `mpn` program 109 MB and every start about 100 ms longer, and the panel starts `mpn` several times for each page. rclone now ships in a second program, `/usr/local/bin/mpn-cloud` (the same source built with rclone), which `mpn` runs only to connect a storage and to copy, list or fetch backups. `mpn` is 19 MB again and starts in 0.02 s instead of 0.18 s on a 1-vCPU server.
- The off-site storage list showed translation keys such as `cld.kind.azureblob` for the storage generated from rclone's list. Each now shows its name, a description and a hint, and a search box filters the list.

### Changed

- Updating has its own page, **Update** in the main menu, instead of a section of Settings.
- The panel and the docs site are in English by default. A browser that asks for Vietnamese or Chinese gets it, and the language menu still switches. Old docs addresses under `/en/` lead to the new ones.

### Upgrade notes

- `mpn update`, the panel's Update button and the installer fetch both programs. A machine updated by 1.2.0, which knows only `mpn`, gets `mpn-cloud` when the new `mpn` runs `mpn panel migrate -apply` at the end of the update.
## [1.2.0] - 2026-11-18

### Added

- Update the panel from the interface (Settings, Updates) or with `mpn update -apply`. Each release's `SHA256SUMS` is signed with minisign, and the panel accepts only a release whose signature matches the key built into the program. The signed comment names the version, so an old release cannot be passed off as a new one. The running program is kept as `/usr/local/bin/mpn.prev` and put back if the panel does not answer after the update.
- Off-site backup copies now go through rclone: Google Drive, S3 (Cloudflare R2, AWS, Wasabi…), Backblaze B2, SFTP, WebDAV (Nextcloud, ownCloud) and FTP/FTPS. A connection is saved only after the panel has written, read back and deleted a test file. The form passes rclone only the fields on a fixed list, so no option can run a command or read a file of the machine.
- An option to see visitors' real addresses when sites are behind Cloudflare (Security, or `mpn security cloudflare -on -apply`). nginx takes the address from `CF-Connecting-IP`, but only on connections from Cloudflare's published networks. Off by default.
- Installing MariaDB or MySQL also installs phpMyAdmin, so the Databases tab can open it straight away.
- `mpn panel migrate` brings a machine installed by an older version to the configuration a fresh install writes. The installer and `mpn update` run it.

### Changed

- The panel listens on the Unix socket `/run/mpn-web/web.sock`, which systemd creates and keeps (`mpn-web.socket`), instead of `127.0.0.1:8780`. Only nginx and phpMyAdmin (group `mpn-front`) can connect. The socket stays while the panel restarts, so no other program can take its place. The client address in `X-Real-IP` is trusted only when the panel listens on that socket.
- New Node.js and Python sites (Debian, Ubuntu) listen on the Unix socket `/run/mpn-app/<site>/app.sock` and open no TCP port. Only nginx can connect. The socket path is in `SOCKET`, and `PORT` holds the same path, because Node.js's `listen(process.env.PORT)` accepts a path. An empty port field means the socket; a port number makes the app listen on `127.0.0.1` as before. Existing sites keep their port. On the RHEL family apps still use a port.
- The setup page `/setup` opens only with a link that carries a one-time key. The installer prints it, the SSH login message shows it until the account exists, and `mpn web setup-link` prints it again. Before, whoever opened `/setup` first created the account.
- Node.js is installed only when `SHASUMS256.txt` carries a valid signature of a Node.js releaser. It is checked with `gpgv` against 29 keys built into mpn, so neither nodejs.org nor a mirror can choose the keys. `gpgv` is in the base packages.
- A backup's MANIFEST holds the SHA-256 of each file and an HMAC made with the machine's own key (`/etc/mpn/backup.key`, mode 0600). A backup downloaded from off-site storage must be signed by this machine, and each file must match its sum.
- A hand-written vHost may not log outside `/var/log/mpn/sites/<site>/`, and directives that read files or affect the whole machine (`include`, `load_module`, `ssl_certificate` outside the site's certificate folders, `*_temp_path`, `*_cache_path`, `user`, `pid`…) are refused. nginx opens log files as root before it switches to the worker account.
- Laravel gets `DB_HOST=localhost` (over the Unix socket), as WordPress and CodeIgniter already did.
- The two-factor QR code is drawn by the panel's own code, replacing the unmaintained go-qrcode library.
- Commands and operations that run as root create folders inside a site's home through open folder descriptors and never follow symbolic links, so the site account cannot use a symlink to point root at another file.
- A database cannot be created with a name that belongs more closely to another site (for example `blog_shop` when a site `blog-shop` exists).
- When too many sign-ins are waiting to hash a password, the panel answers 429 at once instead of queueing, so a password-guessing burst cannot take all the CPU.
- The public source includes the tests, and GitHub Actions runs gofmt, vet, the tests and govulncheck on every push.

### Upgrade notes

- Backups made with 1.1.x are not signed, so they can no longer be downloaded from off-site storage. Backups stored on the machine restore as before.
- A site whose hand-written vHost uses `include` or logs elsewhere reports an error at its next apply until that part is fixed.

## [1.1.1] - 2026-11-14

### Fixed

- Backups now archive the whole `htdocs` folder when the web root lies below it, for example `htdocs/public` for Laravel, Flarum or Symfony. Before, a backup held only `public/` and lacked `config.php`/`.env`, `storage` (uploaded files) and `vendor`, so the site could not run again after a restore. Sites whose web root is `htdocs` itself are unchanged.
- The MANIFEST of those backups has a new line, `files_root=htdocs`, and restore relies on it: older backups (which hold only the web root) are still extracted into the web root as before. mpn 1.1.0 and older cannot read the new MANIFEST, so upgrade before restoring new backups.

## [1.1.0] - 2026-11-13

### Added

- Runs on AlmaLinux, Rocky Linux and CentOS Stream 9 and 10, on both x86_64 and arm64. Nginx 1.28.3 comes from nginx.org and is held with `dnf versionlock`; PHP 7.4 and later from Remi (with EPEL); PHP 7.0 to 7.3, the ModSecurity module and OWASP CRS 4.25.2 from the [el-r1](https://github.com/marixdev/mpn-packages/releases/tag/el-r1) release of mpn-packages; PageSpeed from the [nginx-1.28.3-r3](https://github.com/marixdev/mpn-packages/releases/tag/nginx-1.28.3-r3) release. Every download is checked against a pinned SHA-256.
- MariaDB comes from rpm.mariadb.org and MySQL from repo.mysql.com; the signing keys of both repositories are checked by fingerprint. EL10 has MySQL 8.4 only.
- SELinux stays enabled: the panel labels website folders, logs, PHP-FPM sockets, the venvs of Python sites, Node.js, mailboxes and the panel's port, and turns on `httpd_can_network_connect` so sites can reach their databases and outside services.
- The installer turns off firewalld, because the panel manages the firewall with nftables.
- Mail on the RHEL family: mailbox passwords are hashed with bcrypt (`BLF-CRYPT`), because Dovecot there has no argon2; OpenDKIM listens on port 8891 on loopback, because the SELinux policy does not let Postfix connect to its socket.

### Changed

- The nginx modules now live in the mpn-packages repository (formerly mpn-nginx-modules; the old address still redirects there).

## [1.0.3] - 2026-11-13

### Added

- Runs on ARM machines (arm64, aarch64). The installer recognises aarch64 and downloads `mpn_linux_arm64`. The PageSpeed and ModSecurity modules for arm64 come from the [nginx-1.28.3-r2](https://github.com/marixdev/mpn-packages/releases/tag/nginx-1.28.3-r2) release (built on GitHub's ARM runners, SHA-256 pinned per operating system and architecture). Web mail moves to [mpn-mail 1.0.2](https://github.com/marixdev/mpn-mail/releases/tag/v1.0.2), which has an `mpn-mail_linux_arm64` build.
- Turning on mail removes existing mail servers that would hold port 25 (Exim, Sendmail, OpenSMTPD) before installing Postfix, instead of stopping and asking for them to be removed by hand.

### Fixed

- Mail can be turned on on Debian 13 (and Ubuntu 26.04): the panel recognises Dovecot 2.4 and writes `dovecot.conf` in the new syntax (`dovecot_config_version`, `mail_driver`, the `quota_storage_size` quota). Dovecot 2.3 keeps the old configuration.
- The base packages step installs and enables `cron`: some Debian 13 images do not have it, so the Cron tab could not run any job.

## [1.0.2] - 2026-11-12

### Added

- The file manager has Cut, Copy and Paste, in the right-click menu, on the bar when several items are selected, and with Ctrl+X, Ctrl+C, Ctrl+V. Cut or copied items are remembered per website in the open browser tab, so you can open another folder and paste there. Right-clicking a folder pastes into that folder.
- Copying into the folder that holds the original names the copy `name (copy).ext`, `name (copy 2).ext` and so on. Copies keep the permissions of the original; links and special files are skipped.

### Safety

- Pasting never overwrites: if a name already exists in the target folder, nothing is moved or copied. A folder cannot be pasted into itself or one of its subfolders, and nothing can leave the website's home folder.

## [1.0.1] - 2026-11-12

### Added

- Simplified Chinese interface (`zh`), beside Vietnamese and English. Pick it with the language button in the top bar, also on the sign-in page and `/setup`; on the first visit, the panel chooses by the browser's `Accept-Language`.
- The font stack adds PingFang SC, Microsoft YaHei and Noto Sans CJK SC, because JetBrains Mono has no Chinese characters.

### Changed

- Web mail moves to [mpn-mail 1.0.1](https://github.com/marixdev/mpn-mail/releases/tag/v1.0.1), which has Chinese and follows the panel's language.
- The descriptions of the PHP settings in the Overview tab now follow the selected language; before, they were always in Vietnamese.
- The README is now also in English and Chinese ([README.zh.md](translations/README.zh.md)), with a table of the companion repositories (mpn-mail, mpn-nginx-modules).

## [1.0.0] - 2026-11-12

First release: PHP, Node.js, Python, static and proxy websites; Let's Encrypt SSL; MariaDB/MySQL and phpMyAdmin; email and the mpn-mail 1.0.0 web mail; backups; firewall, ModSecurity, fail2ban, 2FA; monitoring; Vietnamese and English interface.

[1.2.0]: https://github.com/marixdev/mini-panel/compare/v1.1.1...v1.2.0
[1.1.1]: https://github.com/marixdev/mini-panel/compare/v1.1.0...v1.1.1
[1.1.0]: https://github.com/marixdev/mini-panel/compare/v1.0.3...v1.1.0
[1.0.3]: https://github.com/marixdev/mini-panel/compare/v1.0.2...v1.0.3
[1.0.2]: https://github.com/marixdev/mini-panel/compare/v1.0.1...v1.0.2
[1.0.1]: https://github.com/marixdev/mini-panel/compare/v1.0.0...v1.0.1
[1.0.0]: https://github.com/marixdev/mini-panel/releases/tag/v1.0.0
