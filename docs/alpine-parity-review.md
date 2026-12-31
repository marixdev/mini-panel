# Alpine 3.25 release parity checklist

This is an engineering checklist, not a claim of complete support. Keep incomplete features out of the production UI and preserve the memory tier restrictions (128/256 MiB limited; 512 MiB and above full but tuned).

| Feature | RC baseline | Work needed before parity |
| --- | --- | --- |
| nginx / static / reverse proxy | OpenRC, loopback HTTP | Root-only opt-in `mpn site publish -apply` enables website IPv4/IPv6 listeners and rejects unknown hosts; native nftables/OpenRC lifecycle passed both architectures; integrated UI and provider firewall/live acceptance remain |
| PHP 5.6, 7.0–8.5 | native and source runtime plans | PostgreSQL/SQLite drivers and shared bcmath/exif/ftp/soap/sockets tested on PHP 5.6 and 7.0–8.2; native 8.3–8.5 tested separately. Legacy compiled-in modules cannot be toggled; old installed runtimes require a separately planned upgrade. |
| PostgreSQL 17/18 | missing from RC | Candidate passes native 17/18 OpenRC install, service controls, password change and DB removal on both architectures; combined test checks mixed DB recovery; Native PHP PostgreSQL packages added; PHP 8.4 CLI drivers verified on both architectures; all 18 source builds and fresh installs verified on AMD64/ARM64; existing installed source PHP slot upgrade and safe service removal remain |
| MariaDB / SQLite | local management | Validate optional database install, permissions and all restore paths |
| MySQL | not ported; Alpine MariaDB package is not identical | Assess native availability, supported versions and migration; never silently substitute MariaDB |
| Apache Hybrid | OpenRC isolated candidate (ordinary PHP sites) | Two native architecture jobs pass isolated backends, rewrite and switching at 512 MiB; startup rollback observed on failed health check; ordinary PHP selector and integrated regression passed |
| Node.js | RC used system /usr/bin/node | Candidate supports native 18/20/22/24/26, verified on AMD64/ARM64 including concurrent sites, switch and removal; combined regression still required |
| Python | system Python and per-site venv | Candidate provides native Python 3.14 and pip installer, package and lifecycle checks; combined regression still required |
| Go | compiled executable website | Document deployment and runtime; do not start arbitrary privileged executables |
| Redis / Memcached | OpenRC candidate (Redis protocol via Valkey) | Candidate tests passed on AMD64/ARM64: private socket, restart, TCP disabled, in-use removal guard, cleanup and 256 MiB rejection. Server data limits only; hard cgroup cap and PHP cache extensions remain |
| Database web tools | Adminer/phpMyAdmin candidate | TLS on 2611/2613 follows the panel access mode, authenticated login, temporary role exchange and cleanup passed on both architectures; combined gate passed on both architectures; removal remains |
| Security / fail2ban / antivirus | WAF and YARA candidate | YARA native scan and daily cron passed on both architectures; 256 MiB rejected; integrated UI regression tested; Fail2ban native OpenRC/nftables candidate tested on both architectures |
| Email / local DNS | Native OpenRC candidate | Email: SMTP authentication, DKIM, alias delivery, IMAP, local certificate replacement and on-demand Webmail exercised on both architectures. Webmail HTTPS 2612 defaults to public when enabled; loopback remains opt-in. Native BIND primary and secondary agent tested; secondary at 256 MiB. Signed agent SSH provisioning and real public mail CA issuance remain acceptance tests. |
| TLS | custom certificates, loopback | Candidate ACME HTTP/DNS issuance and daily OpenRC cron renewal; real CA issuance and renewal on a public domain still require validation |
| SSH/SFTP | panel-managed access uses loopback | Secure remote opt-in, firewall and isolation, password changes |
| Website runtime tools | OpenRC app runner; PM2, deploy, cron and background tools not all ported | Test every action and ensure privileged helper and UI agree |
| Backups / cloud | local and candidate cloud paths | Mixed databases, file/DB restore, failure recovery, scheduling |
| Custom vhost / aliases / PageSpeed / webmail | AlpineValidate rejects | Port with security boundaries, ensure module availability and matching nginx builds |

Release gate: run native amd64 and arm64 tests, test on 512 MiB with real load, and ensure 128/256 MiB cannot access hidden operations directly. Test upgrades without data loss on an isolated instance, not the current manual review VPS. Re-run all existing RC gates on the final exact commit.

## Candidate verification notes

- Source PHP package prerelease: [alpine-php-3.25-optional-rc1](https://github.com/marixdev/mpn-packages/releases/tag/alpine-php-3.25-optional-rc1). Both archive and dependency-list SHA-256 are pinned. Legacy PHP versions are end-of-life; prefer a supported modern PHP version for new sites.
- Fresh Alpine installations expose only the HTTPS panel on TCP 2610 by default (IPv4 and IPv6); use `mpn alpine-preview -loopback-panel -apply` to require an SSH tunnel. Run `mpn web setup-link` to create the first administrator. Initial panel TLS uses the generated self-signed certificate until a trusted panel certificate is configured. Website publishing is an explicit root action and does not publish SSH. When installed, phpMyAdmin (2611) and Adminer (2613) follow the panel access mode and require panel authentication. Webmail (2612) is public by default when enabled, with an explicit loopback option; its backend always stays private. The managed firewall tracks these public frontends and mail ports (25, 465, 587, 993). Local DNS on the primary adds TCP/UDP 53 when enabled and removes its own rules when disabled; the standalone agent requires the same ports in its host/provider firewall. Provider and host firewall settings are the administrator's responsibility.
- Mail certificate issuance requires public website HTTP for the HTTP-01 challenge and correct DNS. Native container tests verify certificate installation and daemon reload using a test certificate, not a real CA.
- DNS Agent runs separately on the secondary. Alpine uses OpenRC and native BIND, not systemd or a second Panel. Automated SSH installation downloads the latest **signed** release; do not use unsigned RC artifacts in production.
