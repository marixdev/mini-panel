# Low memory profiles (experimental)

Mini Panel detects the guest's total physical RAM and cgroup limits, not available memory or swap. Reserved kernel memory means a nominal 512 MiB VPS can report less than 512 MiB; the current cutoffs are 192 and 448 guest-visible MiB. An unreadable limit is handled conservatively.

| Nominal VPS | Web stack | Optional services |
| --- | --- | --- |
| 128 MiB | Mini Panel, Nginx, static and reverse proxy sites | No PHP, database clients/servers, cache, mail, antivirus or background apps |
| 256 MiB | Above plus PHP-FPM (one worker per pool, 64 MiB default memory limit, 16 MiB OPcache) | SQLite client; no database daemon, cache, WAF, mail, antivirus, local DNS, cron/background apps or app installers |
| 512 MiB+ | Existing full profile | Existing operating-system-specific support |

The web interface and privileged helper both enforce the same policy. The installer omits blocked software and the notification daemon on a fresh limited-profile installation. SSH, operating-system services, firewall, TLS and file management remain available. An unrestricted root shell is not a sandbox.

A restart re-detects capacity. Changing profiles does not delete existing site data, remove packages or stop existing website services automatically. If reducing a live server's RAM, migrate or stop its workloads first. The 256 MiB settings are provisional until measured under actual PHP traffic; multiple pools can exceed the available memory.

SQLite is an embedded database, not an additional service daemon. Adminer and phpMyAdmin are hidden in limited profiles; SQLite browser support is not introduced by this change.
