# Low memory profiles (1.5.0)

Mini Panel detects the guest's total physical RAM and guest/container cgroup limits, not available memory or swap. Individual systemd service limits (such as the web and root helper MemoryMax settings) are not host RAM limits. Reserved kernel memory means a nominal 512 MiB VPS can report less than 512 MiB; the current cutoffs are 192 and 448 guest-visible MiB. An unreadable limit is handled conservatively.

| Nominal VPS | Web stack | Optional services |
| --- | --- | --- |
| 128 MiB (unsupported / best effort) | Mini Panel, Nginx, static and reverse proxy sites | No PHP, database clients/servers, cache, mail, antivirus or background apps |
| 256 MiB | Above plus PHP-FPM (one worker per pool, 64 MiB default memory limit, 16 MiB OPcache) | SQLite client; no database daemon, cache, WAF, mail, antivirus, local DNS, cron/background apps or app installers |
| 512 MiB | Economy: all supported features, tuned PHP/database/Nginx defaults | Optional heavyweight services remain available; enable only what the workload needs |
| 768 visible MiB+ | Existing full profile | Existing operating-system-specific support |

The web interface and privileged helper both enforce the same policy. The installer omits blocked software and the notification daemon on a fresh limited-profile installation. SSH, operating-system services, firewall, TLS and file management remain available. An unrestricted root shell is not a sandbox.

Fresh limited-profile systemd installations omit cron (and Debian's recommended mail dependencies). The tiny profile also installs an idempotent early-boot check of the existing /run tmpfs capacity so systemd can reload its units; it preserves mount flags and does not allocate RAM or modify fstab.

The minimum supported-memory target for 1.5.0 is 256 MiB; 512 MiB or more is recommended. The 128 MiB static-only mode is best effort and no longer a release gate.

A restart re-detects capacity. Changing profiles does not delete existing site data, remove packages or stop existing website services automatically. If reducing a live server's RAM, migrate or stop its workloads first. The 256 MiB settings passed the short booted-guest PHP/SQLite workload; multiple pools can still exceed available memory. Long-duration and production workloads have not been validated.

The 512 MiB economy band is 448–767 guest-visible MiB. It uses one Nginx worker, 1024 worker connections, two on-demand PHP workers per pool, 128 MiB PHP request memory, 32 MiB OPcache, 5-second idle timeout and 250 requests before recycling. MariaDB/MySQL uses 48 MiB InnoDB by default (32 MiB on Alpine), 20 connections and 8 MiB temporary tables; PostgreSQL uses 48 MiB shared buffers, 2 MiB work memory and 16 MiB maintenance memory. The standard Node/Python/Go default is 128 MiB, and Adminer/phpMyAdmin use a single on-demand worker. New per-site caches default to 32 MiB, and the default shared budget for caches/background services is 25% of total RAM (saved user settings and existing slice configurations are preserved when enabling a cache). Database browsers provisioned with a new PHP runtime use the economy OPcache and do not start an unused package-default pool. Explicit site memory limits are preserved. These are not an aggregate memory cap: concurrent apps, multiple PHP versions and large tasks may still exhaust RAM. No existing service is automatically stopped or reconfigured by an upgrade.

SQLite is an embedded database, not an additional service daemon. Adminer and phpMyAdmin are hidden in limited profiles; The native SQLite manager is only available on the Full profile (448 MiB guest-visible RAM and above). Compact can install the SQLite CLI and use the PHP SQLite driver; database management routes remain hidden.

## Booted guest validation

The disposable QEMU workflow boots Alpine 3.25.1 and Debian 13 on x86_64 with 256 or 512 MiB allocated guest RAM and one vCPU. Cloud image initialization runs at 1024 MiB; Mini Panel installation runs at the assigned test RAM with temporary 1024 MiB swap. The guest is then powered off and booted at the same memory allocation, without swap. It checks a real PHP-FPM site using SQLite at 256 MiB or MariaDB at 512 MiB, the panel login route, blocked service installation and routes at 256 MiB, 200 HTTP requests, kernel OOM kill counters and memory snapshots. This is full guest-kernel testing, not a hosted production VPS or a speed benchmark. The candidate pins Nginx 1.30.9 on all supported families and Alpine; glibc modules use the tested, SHA-256-pinned nginx-1.30.9-glibc-rc1 package. Alpine ModSecurity is optional; Alpine PageSpeed was unavailable during those earlier measurements; the native module is now optional on the full memory profile. The earlier booted VM benchmark predates this upgrade.

SQLite PHP drivers are included with fresh distro-packaged PHP installations for Debian/Ubuntu, native Alpine and Remi RHEL. Older bundled RHEL PHP builds must be verified individually. Adminer's upstream SQLite driver is supported, but Mini Panel's current PostgreSQL-specific ticket integration does not safely authorize database file paths; do not expose a standalone Adminer with arbitrary filesystem access.

The four required booted VM jobs (Alpine/Debian × 256/512 MiB) passed in [run 52455725773](https://github.com/marixdev/mini-panel/actions/runs/52455725773). They assert zero swap, zero kernel OOM kills (including during boot), and the workload. The historical 128 MiB tests were not consistently successful, so 128 MiB is excluded from required CI and is not supported. Tiny Go processes use a 16 MiB soft runtime memory target, one logical processor, and earlier garbage collection; CLI/root processes no longer parse web templates or copy assets at startup.
