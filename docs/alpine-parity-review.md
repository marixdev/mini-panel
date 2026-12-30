# Alpine 3.25 release parity checklist

This is an engineering checklist, not a claim of complete support. Keep incomplete features out of the production UI and preserve the memory tier restrictions (128/256 MiB limited; 512 MiB and above full but tuned).

| Feature | RC baseline | Work needed before parity |
| --- | --- | --- |
| nginx / static / reverse proxy | OpenRC, loopback HTTP | Public website listeners and firewall testing, same nginx version |
| PHP 5.6, 7.0–8.5 | native and source runtime plans | Driver and extension coverage (including PostgreSQL), remove workflow, per-site isolation |
| PostgreSQL 17/18 | missing from RC | Candidate adds native OpenRC install, service controls and DB operations; prove backups/restores, PHP drivers, Adminer and safe removal before release |
| MariaDB / SQLite | local management | Validate optional database install, permissions and all restore paths |
| MySQL | not ported; Alpine MariaDB package is not identical | Assess native availability, supported versions and migration; never silently substitute MariaDB |
| Apache Hybrid | rejected by AlpineValidate | Isolated per-site Apache service, FastCGI socket, nginx proxy, config validation, rollback, resource profiles |
| Node.js | website runtime uses system /usr/bin/node | Install native runtime from Services, version selection only when actually available; multi-version archives require musl builds, not glibc Debian packages |
| Python | system Python and per-site venv | Install native interpreter and pip via Services, validate version, isolation |
| Go | compiled executable website | Document deployment and runtime; do not start arbitrary privileged executables |
| Redis / Memcached | absent from Alpine services | Per-site Unix socket, service lifecycle, resource limit, ownership and isolation |
| Database web tools | Adminer/phpMyAdmin disabled | Adapt PHP/nginx handlers and temporary roles, verify site ownership and clean expiry |
| Security / fail2ban / antivirus | WAF partially ported | Port and test other service adapters; do not expose unimplemented operations |
| Email / local DNS | unported service routes | Native packages, configuration, isolated state and OpenRC start/reload |
| TLS | custom certificates, loopback | Automated ACME issue, renew, failure rollback and public validation |
| SSH/SFTP | panel-managed access uses loopback | Secure remote opt-in, firewall and isolation, password changes |
| Website runtime tools | OpenRC app runner; PM2, deploy, cron and background tools not all ported | Test every action and ensure privileged helper and UI agree |
| Backups / cloud | local and candidate cloud paths | Mixed databases, file/DB restore, failure recovery, scheduling |
| Custom vhost / aliases / PageSpeed / webmail | AlpineValidate rejects | Port with security boundaries, ensure module availability and matching nginx builds |

Release gate: run native amd64 and arm64 tests, test on 512 MiB with real load, and ensure 128/256 MiB cannot access hidden operations directly. Test upgrades without data loss on an isolated instance, not the current manual review VPS. Re-run all existing RC gates on the final exact commit.
