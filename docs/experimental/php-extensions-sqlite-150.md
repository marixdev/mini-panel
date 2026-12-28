# Mini Panel 1.5.0: small-server database and PHP runtime design

## Support target

Aim for 256 MiB minimum with disk swap, 512 MiB recommended. The Alpine
single-site clean install passed the short 256 MiB benchmark; reboot
readiness is not yet proven (SSH refused both at 128 and restored 256).
Do not claim production support until boot, install, upgrade and endurance
tests pass. Keep existing 512 MiB tuning floor until an independently
measured lower-tier profile is ready. SQLite must not require MariaDB,
PostgreSQL, or a new daemon. Existing WordPress sites must not be migrated
automatically. The SQLite Services row initially installs the native CLI
and its dependencies only; PHP drivers and website DB integration follow.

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
Stream 9/10. Alpine 3.25 is experimental and currently only PHP 8.4 is
ported. Alpine has PHP 8.3/8.4/8.5 native packages; verify all native
versions per architecture. Older versions cannot be obtained merely by
changing an apk package prefix. Plan independent, parallel-installable
musl runtime builds with matching dependencies and patches (in
mpn-packages), separate versioned INI paths, CLI, FPM, extensions, OpenRC
service definitions and security/EOL labeling. Do not depend on mixing
Alpine release repositories. Verify SQLite PDO and sqlite3, ionCube
availability, app install, site isolation, PHP version switch, service
restart, uninstall and upgrade. Add CI matrix for each available PHP
version and OS across x86_64/aarch64, including real VM boot and 256 MiB
load tests. Only advertise combinations that pass; do not promise a vendor
loader for every legacy musl/architecture combination.
