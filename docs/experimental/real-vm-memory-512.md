# Experimental real-VM memory comparison (512 MiB)

Date: 2026-12-28. Same disposable Linode Nanode, 1 x86-64 vCPU; its configuration profile limited guest RAM to 512 MiB. The guest reported 466.95 MiB on Alpine 3.25.1 and 464.09 MiB on Debian 13. These are booted guests, not Docker memory measurements.

## Reproduction

- [Alpine optimized real-VM run](https://github.com/marixdev/mini-panel/actions/runs/52261103614), source commit `c3291b6`.
- [Debian default and aligned real-VM run](https://github.com/marixdev/mini-panel/actions/runs/52267113667), source commit `4bd6bce`.
- Both install Nginx, PHP 8.4, MariaDB, the panel and a fresh WordPress site; probe the content of a generated post on loopback. Optional PageSpeed and phpMyAdmin are omitted. Debian uses the production installer steps except the optional PageSpeed step, with provider swap left unchanged. The Debian panel includes its extra notify process and timers; Alpine uses experimental OpenRC services and is not feature-complete.
- RAM used is MemTotal minus MemAvailable. PSS is sampled per process; swap is reported separately. Peak is the highest sampled value, not a guaranteed instantaneous maximum.
- Each profile: 20 sequential HTTP requests, 40 requests by four workers, then 200 requests by four workers, checking the response content. Duration includes sample-loop overhead.

| Measurement (MiB unless noted) | Alpine optimized | Debian default | Debian aligned |
|---|---:|---:|---:|
| Bare OS | 71.44 | 84.70 | same guest |
| Base services | 136.79 | 203.60 | not measured separately |
| Panel idle | 173.48 | 255.27 | not measured separately |
| WordPress idle | 211.15 | 273.89 | 228.22 |
| Peak sampled RAM | 229.84 | 297.98 | 252.09 |
| Peak swap used | 1.20 | 88.34 | 70.01 |
| After extended load | 211.43 | 255.68 | 228.53 |
| Extended 200 requests, seconds | 21 | 19 | 17 |
| OOM kill count | 0 | 0 | 0 |
| Root filesystem used at end | 937 | — | 1872 |

Debian aligned uses the same experimental 32 MiB InnoDB buffer pool, 16 MiB Aria page cache, 20 DB connections, 8 MiB temporary tables, two PHP workers per site, 32 MiB OPcache, GOGC=50 and GOMEMLIMIT=48MiB. The aligned configuration was applied after the default run on the same booted guest, so swap and cache carryover can affect comparisons. It is a lab-only configuration, not a production default. No OOM kills were reported; all 260 requests in each profile succeeded. The single extended interval is not a long-term production concurrency or latency guarantee. Package versions, kernel, startup services and installer differences mean the numbers are not a pure libc comparison.

## Release implications

Alpine is promising for small single-site workloads, but this does not establish a general 512 MiB production SLA. Debian also passes the workload. Before release, validate longer load, multiple sites, backups, updates, reboot persistence, module compatibility and external access/security. PageSpeed ARM64 remains unverified. Do not merge the experimental branch to main on these benchmark results alone.
