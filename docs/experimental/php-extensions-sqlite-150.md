# Mini Panel 1.5.0: small-server database and PHP runtime design

## Support target

The support target is 256 MiB minimum, 512 MiB recommended; 128 MiB is
best effort and intentionally outside the release gate. The four booted
Alpine/Debian 256/512 MiB tests with no runtime swap passed in
[run 52455725773](https://github.com/marixdev/mini-panel/actions/runs/52455725773).
Alpine is still an experimental platform, not a production-supported install
target. SQLite requires neither MariaDB nor PostgreSQL nor a new daemon.
Existing WordPress sites must not be migrated automatically.
The SQLite Services row installs the native CLI and its dependencies;
PHP SQLite/PDO drivers are verified by integration tests.

## Adminer and secure SQLite database access

Upstream Adminer supports SQLite. The existing installed Adminer is 6.3.2,
uses a temporary PostgreSQL role, and its plugin hardcodes pgsql and a
database-name pattern. SQLite's filesystem trust model is different.
Do not unblock arbitrary paths or use the existing PostgreSQL role as a
file permission. Do not run SQLite Adminer as root or a global account
with access to all site files.

References: https://www.adminer.org/ and
https://www.adminer.org/en/sqlite/

Implement site-owned SQLite records with stable identifiers, a dedicated
private database directory outside public docroots, generated filenames,
ownership checks and safe path traversal (including symlinks and races).
Use the existing site authorization and single-use ticket flow, bind any
browser session to an allowed site and database ID, then open only that
database under the site's Unix identity or a least-privilege isolated
worker. Restrict SQLite ATTACH and other file operations; use filesystem
isolation as the actual boundary. Audit creation, deletion and restore;
use the SQLite online backup API or a consistent WAL-aware snapshot.
Test cross-site tickets, traversal, symlinks, ATTACH, expired and reused
tickets, database backups and restore. Preserve PostgreSQL Adminer.
Do not expose SQLite Adminer until these checks pass.

### SQLite private file and snapshot foundation (candidate)

`internal/sqlitefiles` now opens a site's private `~/.mpn-sqlite`
directory only under that website's Unix account, refusing root, paths from
the user, symbolic links, hard-linked files and non-private permissions.
The generated database ID determines the file. Its SQLite-managed read-only
snapshot exports committed WAL data into a fresh private filename; the
unit tests exercise an active WAL and link/path rejection. The file layer also provides canonical ID enumeration, streaming of a consistent
snapshot with temporary-file cleanup, and bounded integrity-checked restore to
a new database via an atomic no-replace rename. The browser is still pending; the signed panel backup and restore integration
is described below.
The Unix account is the security boundary: filesystem identity checks
around operations are additional safeguards, not a claim of race-proof
SQLite VFS sandboxing against the same UID.

## PHP extensions in website Overview

Show actual runtime version, installed modules and per-site effective
enabled/disabled state; show dependencies and unavailable/built-in modules.
Allow only a fixed server-side extension ID allowlist. Never accept user
supplied .so paths, INI text or system shell commands.

A regular PHP module or Zend extension can be loaded at PHP master process
startup; a shared FPM master for one version cannot reliably unload
arbitrary startup extensions per pool. PHP-FPM pool php_admin_value is for
supported settings, not general per-site dynamic-module loading. Use the
existing shared PHP-FPM when inheritance suffices; for an explicit divergent
module profile create a site-specific, on-demand PHP runtime with independent
startup INI / scan directory, socket, user and lifecycle. CLI and app installer
must see the same module profile. Define safe defaults and mandatory modules;
check dependencies, config test, staged switch and rollback. On low RAM,
prefer lazy startup and stop unused runtimes. Do not pretend a global
phpenmod/phpdismod change is a per-site switch or restart other websites.

Reference: https://www.php.net/install.fpm.configuration

### Startup profile compiler (candidate)

The `internal/phpmodules` compiler clones trusted, root-owned scan files,
accepts a finite extension ID list, refuses ambiguous or built-in modules,
and keeps required/inherited modules unchanged. It can omit a uniquely
identified standalone dynamic extension snippet or stage a verified ionCube
loader from its fixed installation location. It compares the actual FPM and
CLI module sets after startup, including dependencies, before any profile
may be used. Native Alpine CI exercises the generated profiles without
modifying the installed runtime. This is groundwork only: the isolated
service lifecycle, persisted per-website profile, backup/restore, user
controls and cross-distribution tests must be completed before enabling it
in production.

## ionCube Loader

Install the matching official ionCube Loader artifact as part of installing a
PHP runtime where a compatible vendor loader exists. Do not load it globally
by default and never overwrite existing opt-in settings on upgrade. User
selects ionCube per site. It is a Zend extension, not an ordinary PHP module.
Verify PHP version, API, architecture, libc (glibc vs musl), loader file
integrity and PHP startup before enabling. Use official vendor downloads,
not arbitrary URLs or redistributing unverified closed-source binaries.
For unsupported vendor combinations report unavailable explicitly rather
than installing an incompatible file. Validate both x86_64 and aarch64
where vendor artifacts exist; PHP 5.6 and 7.x are legacy/EOL and must be
labeled accordingly.

References: https://www.ioncube.com/loaders.php and
https://www.ioncube.com/news.php (musl loaders from 14.4.0; PHP 8.5 full
release from 15.5.0).

## PHP / distribution compatibility matrix

The existing common list is 5.6, 7.0–7.4, 8.0–8.5. Current supported targets:
Debian 12/13; Ubuntu 22.04/24.04/26.04; AlmaLinux, Rocky Linux, CentOS
Stream 9/10. Alpine 3.25 is experimental. PHP 8.3/8.4/8.5 use native packages;
PHP 5.6, 7.0–7.4 and 8.0–8.2 use parallel-installable source builds with
pinned SHA-256 archives and dependency lists. Both architectures passed
the [source PHP lifecycle test](https://github.com/marixdev/mini-panel/actions/runs/52457545342)
(install, PHP-FPM web requests, SQLite, reload and remove).
This does not establish production readiness, complete per-site extension
controls, every application compatibility combination or vendor loader
availability. Legacy/EOL PHP versions remain explicitly risky.

### Alpine native extension-control candidate

The development branch now persists optional module overrides per website
and exposes a separate extension form in Overview for ordinary Nginx PHP
websites using native Alpine PHP 8.3–8.5 on the 512 MiB-and-up resource tier.
A site with no overrides uses the shared pool; a divergent profile uses its
own root-owned scan directory, OpenRC FPM master, on-demand workers and
private Unix socket. Profile identifiers are derived from the validated site
name, PHP version and override values. The helper validates the compiled
module set before starting the target master, switches nginx only after the
socket is ready, and retires the old runtime. The settings store changes last.
Reset overrides before changing PHP version or installing a managed app.
The per-site PHP CLI/terminal continues to use the system configuration:
the standalone startup probe checks CLI compatibility, but no wrapper is
installed for the site account. Thus this is a web-runtime feature, not
yet a complete per-site CLI profile.

The native CI workflow now exercises two websites on the same PHP version,
including changing SQLite on only one, ionCube on compatible x86_64,
re-apply, ordinary PHP settings, rejection of invalid module IDs and reset.
Do not declare production readiness until those jobs pass, and verify
512 MiB boot/reboot, PHP package updates, failure recovery and service
cleanup. Debian/Ubuntu/EL and custom-built legacy PHP profiles remain
unavailable until their lifecycle tests are completed. 256 MiB remains the
minimum panel target; independent PHP masters are not offered on that tier.

### Legacy Alpine PHP and Debian/Ubuntu extension controls

The [source-runtime profile integration](https://github.com/marixdev/mini-panel/actions/runs/52473922104)
passes on AMD64 and ARM64 for all nine source runtime versions. On AMD64,
PHP 7.1–7.4 and 8.1–8.2 also pass enable/reset of an isolated website's
staged ionCube loader while global CLI remains disabled. All compiled-in
modules are read-only in these profiles, and missing vendor loaders are
reported as unavailable. On Alpine ARM64 the vendor loader remains
unavailable. HTTP tests use bounded readiness retries after nginx reload,
not a guarantee of uninterrupted in-flight requests.

Debian/Ubuntu native PHP 8.3–8.5 have an isolated systemd master for
divergent PHP extension profiles, with the [512 MiB boot/reboot matrix](https://github.com/marixdev/mini-panel/actions/runs/52465776340)
passing. The [RHEL-family SELinux lifecycle matrix](https://github.com/marixdev/mini-panel/actions/runs/52475257794)
has now passed on booted AlmaLinux 9/10 x86_64 guests at 2 GiB with PHP
8.4, confirming site-local SQLite disable and ionCube enable, global CLI
unchanged, isolated master and socket labels, reboot, reset and removal
under Enforcing. Modern EL profiles are available in the candidate, while
other PHP versions, architectures and memory tiers still need separate
coverage. Debian/Ubuntu and EL legacy extension profiles remain separate
release work; do not advertise them as enabled.

### Managed SQLite archive integration (candidate)

The database tab now uses the marked website Unix account for private SQLite
creation and listing. Local backup archives contain a compressed WAL-consistent
snapshot per canonical ID, authenticated by the signed manifest; retention,
verification and cloud upload/fetch understand the separate payload filenames.
Restore uses the existing full-role, action-protected POST route, into an
explicit NEW database ID, never overwriting an active database. CLI equivalents:
`mpn sqlite create -site NAME -id ID -apply`, `mpn sqlite list -site NAME`, and
`mpn sqlite restore -site NAME -backup STAMP -id ID -as NEW_ID -apply`.
SQLite images are limited to 64 GiB, and each site's managed directory to 256
IDs. Existing non-managed SQLite files are not discovered automatically.
The [Alpine end-to-end matrix](https://github.com/marixdev/mini-panel/actions/runs/52524608583) passed on AMD64 and ARM64. The [separate platform matrix](https://github.com/marixdev/mini-panel/actions/runs/52525109832) passed all 14 jobs on Debian 12/13, Ubuntu 22.04/24.04/26.04 and AlmaLinux 9/10 on both architectures. The [Alpine WebDAV off-site lifecycle](https://github.com/marixdev/mini-panel/actions/runs/52529786332) also passed on both architectures: upload, verification, retention, fetch and SQLite restore. Browser SQL editing, safe deletion of active files, final lifecycle verification and translations remain separate gates. SQLite snapshots do not make
a multi-database website restore atomic.

### Site-local read-only SQLite browser (candidate)

Mini Panel now has a native SQLite preview under the existing website
Databases tab. Unlike the PostgreSQL Adminer integration it does not start
a PHP service, issue SQL credentials, or accept arbitrary SQLite paths.
A delegated account must have at least Manage on the exact current site
generation and the administrator-enabled database-browser permission.
The root helper starts a short-lived worker as that site's marked Unix
account, with a ten-second timeout and soft Go memory target. The database
is opened read-only, with trusted schema disabled, and the worker accepts
only a canonical ID and an ordinary table name. Catalog verification and
preview run in one read transaction, excluding views, virtual and shadow
tables; output is capped at 50 tables, 20 columns and 20 rows, with short
cell previews, and HTML content is escaped. No arbitrary SQL is accepted.
The endpoint is unavailable on the 256 MiB minimum profile.

This is not Adminer or a general SQL editor. Live-file deletion remains
unavailable: a SQLite file may still be open in an application's process,
including WAL/SHM writers; an exclusive transaction or an apparently idle
file is not sufficient to guarantee safe unlink. Use the existing verified
backup and new-ID recovery workflow. Do not advertise write/delete support
until an offline maintenance and recoverable retirement workflow is tested.

The [14-job platform matrix](https://github.com/marixdev/mini-panel/actions/runs/52533913015)
passed the CLI read-only preview and cross-site worker refusal on AMD64 and
ARM64. The [private database tests](https://github.com/marixdev/mini-panel/actions/runs/52534292105)
passed on both architectures (WAL, identifier quoting, bounded BLOB,
view/path/symlink rejection). A real authenticated UI test is included in
the Alpine panel workflow; final RC integration and deploy are separate.
