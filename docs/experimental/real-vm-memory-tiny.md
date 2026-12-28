# Disposable Linode 256/128 MiB Alpine benchmark

Date: 2026-12-28. Experimental branch only; not a supported production installer.

Real Linode Nanode instance, 1 vCPU, provider configuration memory_limit
(no container). Alpine 3.25.1, Nginx, MariaDB, PHP 8.4, Mini Panel root/web
and loopback SSH. Retained the previously measured 512 MiB tuning profile:
32 MiB InnoDB, 20 DB connections, 32 MiB OPcache, 2 PHP workers,
Go GOGC=50 and GOMEMLIMIT=48MiB; approximately 495 MiB disk swap.
Whole-guest used RAM = MemTotal - MemAvailable.

## 256 MiB: fresh install PASS

Kernel MemTotal 215.33 MiB, bare OS 63.38 MiB, base services 130.57 MiB,
panel idle 146.31 MiB, WordPress idle 161.43 MiB, maximum sampled 175.04 MiB,
final recovered 152.59 MiB. Swap peak 69.82 MiB. Zero kernel OOM kills.
All 260 measured HTTP requests returned the expected synthetic WordPress post;
200 requests at four workers took 21 seconds. Uninitialized panel setup endpoint
returned the expected locked HTTP 403 (not an authenticated panel-session test).

The first attempt installed WordPress but incorrectly treated the locked setup
response as a failure. The second attempt corrected this and completed.

## 128 MiB: reboot readiness FAIL

After successful 256 MiB test, changed the same instance's provider limit to
128 MiB and rebooted the existing install. Provider reported running but
independent GitHub Actions TCP/22 and SSH checks were refused five times at
10:08 UTC (over five minutes after the change). No authenticated guest
measurement or WordPress load test could be obtained. Root cause (kernel,
OpenRC, SSH or memory pressure) is not established. No clean install attempted
at 128 MiB. Restored the dedicated test instance's configured limit to 256 MiB
and requested reboot. Provider confirmed running at 256 MiB, but follow-up
SSH diagnostics also received connection refused after restoration (five
attempts at 10:11 UTC). This means the failure cannot be attributed to the
128 MiB limit alone; the reboot/SSH path must be fixed or diagnosed with the
console before repeating. The waiting 128 MiB benchmark will not pass.

## Evidence

- [Initial 256 MiB run](https://github.com/marixdev/mini-panel/actions/runs/52270050703)
- [Successful 256 MiB artifact and 128 MiB reboot attempt](https://github.com/marixdev/mini-panel/actions/runs/52270874774)
- [Independent SSH readiness diagnostic, attempt 1 (128 MiB)](https://github.com/marixdev/mini-panel/actions/runs/52272663669/attempts/1)
- [Follow-up SSH diagnostic, attempt 3 (returned to 256 MiB)](https://github.com/marixdev/mini-panel/actions/runs/52272663669/attempts/3)

This is a short single-site test with disk swap, not long-duration stability
or production support. Debian 256/128 MiB not tested in this experiment.
