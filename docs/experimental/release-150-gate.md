# 1.5.0 candidate release gate

This is a development-branch checklist, not a stable release announcement.
Never promote the candidate, update the public installer or announce Alpine
production support solely because a package or unit-test job passed.

## Resource targets

- 256 MiB minimum target: panel + nginx with a restricted service set.
- 512 MiB: economy defaults, lazy services, no assumption that swap exists.
- 128 MiB: best effort, not a required release test.
- The earlier booted Alpine/Debian 256/512 MiB no-runtime-swap matrix [passed](https://github.com/marixdev/mini-panel/actions/runs/52455725773).
- The fresh nginx candidate [booted VM matrix](https://github.com/marixdev/mini-panel/actions/runs/52462129985)
  passed all four jobs without runtime swap or OOM kills. These are real
  booted QEMU guests with capped physical RAM, not rented VPSs.

| Guest | Configured RAM | Used after recovery | Available after recovery |
|---|---:|---:|---:|
| Alpine | 256 MiB | 98.79 MiB | 116.54 MiB |
| Debian | 256 MiB | 117.15 MiB | 95.91 MiB |
| Alpine | 512 MiB | 163.81 MiB | 302.16 MiB |
| Debian | 512 MiB | 213.84 MiB | 250.85 MiB |

The [post-EL-change booted memory matrix](https://github.com/marixdev/mini-panel/actions/runs/52475257693)
again passed all four Alpine/Debian 256/512 MiB jobs. The
[fresh Alpine preview installer](https://github.com/marixdev/mini-panel/actions/runs/52475724657)
also passed all four container jobs (256/512 MiB, amd64/arm64), including
first website creation and refusal to reinstall on a non-fresh host.
This provides the explicit `mpn alpine-preview -apply` entry point, which
keeps access loopback-only and is not the published stable installer.

The configured RAM and guest-reported MemTotal differ because the kernel
reserves memory. The measurements are from the lab workload, not a
guarantee of production capacity.

## Current package candidate

The branch pins nginx 1.30.9 for fresh installations, including Alpine.
The glibc [package candidate](https://github.com/marixdev/mpn-packages/releases/tag/nginx-1.30.9-glibc-rc1)
contains both PageSpeed and ModSecurity for Debian, Ubuntu and EL 9/10
on amd64/arm64. The published manifest was verified against all 29 payload
digests (28 modules plus CRS). Alpine uses a separate musl-native build and exact nginx APK revision.
Do not install the glibc modules on Alpine.
The [package-install workflow](https://github.com/marixdev/mini-panel/actions/runs/52462967581) passed all 14 jobs, loading both modules in all seven
glibc targets on both architectures, including an HTTP smoke test. The
production upgrade/rollback with existing loaded modules remains a separate gate.

## PHP and SQLite

- [All Alpine source PHP versions](https://github.com/marixdev/mini-panel/actions/runs/52457545342)
  passed installation, website request, SQLite, reload and removal on both
  CPU architectures in the source-runtime lab.
- [Native PHP 8.3–8.5](https://github.com/marixdev/mini-panel/actions/runs/52462129981)
  passed on both CPU architectures, including in-place website changes.
  The site-local config compiler and CLI/FPM module probes passed; ionCube
  was tested on x86_64, not enabled on Alpine ARM64 where a compatible
  vendor loader is not available. When enabled in a profile, JIT is turned
  off locally to avoid the loader's opcode handler conflict.
- [Legacy source profile integration](https://github.com/marixdev/mini-panel/actions/runs/52473922104)
  passed on both architectures. Alpine x86_64 verified per-website ionCube
  enable and reset on PHP 7.1–7.4 and 8.1–8.2; unsupported loaders and
  compiled-in modules are explicitly unavailable. A transient HTTP 502 was
  seen during an nginx reload in an earlier attempt. The bounded HTTP
  readiness retry passed; zero-downtime cutover has not been established.
- Modern EL PHP isolated profiles are ported. Both [booted AlmaLinux 9 and 10 guests](https://github.com/marixdev/mini-panel/actions/runs/52475257794)
  passed the PHP 8.4 SQLite/ionCube per-site isolation, shared CLI state,
  reboot persistence and reset/remove checks with SELinux Enforcing and
  verified HTTPD process, configuration and socket labels. These are
  2 GiB x86_64 platform tests, not EL 512 MiB benchmarks. The other
  modern EL versions and EL legacy runtimes still need their own lifecycle
  coverage before wider support claims.
- SQLite is optional and requires no service daemon. Managed private SQLite
  creation, listing, signed WAL-aware backup and recovery to a new ID passed
  the [Alpine integration](https://github.com/marixdev/mini-panel/actions/runs/52524608583)
  and the [14-job glibc platform matrix](https://github.com/marixdev/mini-panel/actions/runs/52525109832).
  The controls are offered on the 512 MiB-and-up profile. Safe browser SQL
  access (including Adminer isolation) and safe removal are not complete.
  Follow [the remaining design](php-extensions-sqlite-150.md).
- Keep incomplete features unavailable in the panel. Before advertising
  them, complete the integrated service lifecycle, UI, authorization,
  backup/restore and cross-site isolation tests.

## Security and release verification

- The candidate [regression](https://github.com/marixdev/mini-panel/actions/runs/52462130059)
  and [packaging/vet](https://github.com/marixdev/mini-panel/actions/runs/52462129993)
  workflows passed. Re-run all regression, vet, action-protection and packaging checks on
  the exact commit being promoted. Verify delegated custom vhost editing
  is limited to global administrators, roles do not carry over to a
  recreated site, database browser tickets bind to the requested database,
  and TOTP step-up is enforced only for the selected account actions.
- The [upgrade and backup compatibility matrix](https://github.com/marixdev/mini-panel/actions/runs/52465776211)
  passed upgrades from 1.4.0 and 1.4.1 on the previous candidate. Recheck
  on the final release commit, preserving sites, DNS, accounts, TLS and backups. Recheck the nginx ABI upgrade with existing
  loaded modules and failure rollback; unit/script syntax tests alone are
  not sufficient.
- Keep the Alpine Linode manual-review host separate from production.
  The [earlier loopback-only review deployment](https://github.com/marixdev/mini-panel/actions/runs/52457545281)
  passed on commit `6e7aaaff`. It is not the current release candidate.
  The in-place refresh workflow now requires an independently verified
  ED25519 host fingerprint, temporary key enrollment and the exact lab
  marker. It snapshots stopped panel state and restores the prior binary
  and data on a failed candidate; the rollback smoke tests must pass
  before deployment. Deploy the exact candidate after automated gates pass, then manually
  check login/2FA, site lifecycle, PHP, permissions, services, persistence
  after reboot, and resource usage. Review changes with the maintainer.
- Only after the maintainer accepts the completed feature scope and
  candidate should the release owner finalize the translated notes,
  signing, assets and stable publication. No stable tag has been created.

## Backup hardening follow-up

The current candidate verifies the local MANIFEST identity, HMAC, selected payload checksums and gzip integrity before any restore mutation (all OSes). Pre-1.2 unsigned local backups require an explicit root CLI `-allow-legacy-unsigned` opt-in; bad signatures are never accepted. Per-site locks serialize backup, restore, retention and cloud fetch/sync. Retention refuses to delete older backups when a newer retained backup fails verification. Incomplete backups are retained for diagnosis. This is not an atomic point-in-time restore: existing overlay restore semantics remain. Daily Alpine backups on the 512 MiB-and-up profile and manual backups on the lower tier passed the local lifecycle tests. The integrated SQLite archive/recovery matrix and the Alpine WebDAV lifecycle have now passed. Atomic whole-site restore, additional cloud-provider tests and deployed upgrade compatibility remain separate release gates.

## Alpine application runtime follow-up

The isolated runtime branch passed [the OpenRC AMD64 and ARM64 integration jobs](https://github.com/marixdev/mini-panel/actions/runs/52522144617) for Node.js, Python and Go in the 512 MiB profile. The smoke tests exercise HTTP, restart, site removal, and non-root/no-new-privileges process boundaries. This does not validate every supported runtime version or public internet exposure. Re-run the combined backup/runtime checks on the integrated candidate before promotion.

The root-only `mpn backup verify -site NAME -backup STAMP` command verifies the complete recovery point without extracting it or accessing database servers. It refuses missing keys rather than creating a replacement. The integrated OpenRC test checks success and tamper refusal. SQLite private-file recovery unit tests passed on [both CPU architectures](https://github.com/marixdev/mini-panel/actions/runs/52522968198), and SQLite snapshots are now integrated into signed website backup archives.

## Off-site backup follow-up (candidate)

The Alpine 512 MiB-and-up preview installer accepts a trusted native
`-cloud-binary /absolute/path/to/mpn-cloud` build. Without the helper, or on
a lower-memory profile, off-site controls remain unavailable. The Alpine
launcher reserves a kernel flock before starting a detached transfer,
passes that descriptor through exec, and uses low-priority soft Go memory
targets. The daily OpenRC/crond job is installed only when a storage
connection succeeds. Each local payload is authenticated before upload;
remote retained backups are downloaded and authenticated before pruning
older remote copies, and local retention compares actual bytes rather than
only sizes. Verification can require additional disk space/network time;
failures leave older copies in place. Upgrades must not replace the helper
while an old PID-file-based transfer is active. The native 512 MiB WebDAV
fixture [passed on AMD64 and ARM64](https://github.com/marixdev/mini-panel/actions/runs/52529786332): real signed SQLite backup upload, same-size corruption,
local retention, remote retention and fetch/restore, including the authenticated web backup page. Provider-specific live credentials and production upgrade tests remain separate. The [expanded lifecycle](https://github.com/marixdev/mini-panel/actions/runs/52530457099) also passed on both architectures, including restoring website files and refusing retention when the signing key is missing without creating a replacement. The [SQLite platform matrix](https://github.com/marixdev/mini-panel/actions/runs/52530457070) and [low-memory regression](https://github.com/marixdev/mini-panel/actions/runs/52530457212) passed again on the same code commit.

## Alpine native WAF candidate

The [native Alpine integration](https://github.com/marixdev/mini-panel/actions/runs/52538397816)
passed on both AMD64 and ARM64 in 512 MiB no-swap containers: peak cgroup
memory was approximately 231 MiB and 238 MiB respectively, with zero OOM
kills. The tested lifecycle covers root-only staging, checksum/symlink
refusal, off/detect/block, authenticated web controls, rollback on invalid
configuration, continued panel access and OpenRC nginx restart. These are
container workload measurements, not a rented VPS or a capacity guarantee.

The Alpine compatibility workflow now uploads native module payloads only
after the lifecycle passes, and assembles an unsigned
`unsigned-alpine-waf-1.5.0-rc1-<commit>` artifact only if both architecture
jobs succeed. It verifies each architecture, module/metadata/CRS hashes,
pinned CRS digest and source/run provenance. Use the matching commit's
panel binaries from the release-candidate workflow. Follow the bundled
README on an isolated preview host; these short-lived Actions artifacts
are not signed release assets. WAF staging is root-only, exact Alpine 3.25
nginx APK 1.30.9-r0, available on the 512 MiB-and-up profile, and off by
default. Alpine PageSpeed, stable module distribution and deployed upgrade
compatibility are separate gates.

The [candidate packaging run](https://github.com/marixdev/mini-panel/actions/runs/52577846462)
passed both architecture jobs and assembly. Its matching
[panel binaries](https://github.com/marixdev/mini-panel/actions/runs/52577846463)
and [OpenRC panel integration](https://github.com/marixdev/mini-panel/actions/runs/52577846451)
also passed on commit `72fd89dd`. No stable WAF publication is implied.

## Alpine PageSpeed native build experiment

The glibc PageSpeed module is not a valid Alpine module. The upstream
We-Amp module-v2.8.1 build script has Debian/Ubuntu/EL target recipes,
requires Bazel 8.8.1, and relies on toolchains and executables that need
musl-specific investigation. The experimental `alpine-pagespeed.yml`
workflow checks out upstream commit
`36b84789366e33976a24bb6e3fbee8a42f804ce4` and tests both native CPU
architectures in Alpine 3.25. It verifies the Bazel distribution ZIP
against the upstream GitHub release asset digest, checks native C++20,
bootstraps Bazel with the local JDK and narrowly scoped large-file alias
changes, then attempts the real nginx target against the exact Alpine
nginx 1.30.9-r0 APK source. A successful action requires ELF inspection and
nginx configuration/load success. Failure is a real failing job with
diagnostic logs, not a completed build or a release artifact. No glibc
compatibility layer, edge packages or production control is enabled.

The full upstream PSOL archive/nginx ABI relink, actual HTTP rewrites,
512 MiB memory profile, restart/rollback and module provenance for release
must still pass before PageSpeed can be offered on Alpine. The initial
experiment may encounter Java/protobuf/Python toolchain blockers; keep
the feature hidden until it is validated.

The [first PageSpeed experiment](https://github.com/marixdev/mini-panel/actions/runs/52582210409)
successfully bootstrapped Bazel 8.8.1 natively on AMD64 and reached the
actual PageSpeed source compilation. It stopped at the CSS parser's
missing `gperf` executable; this is not a completed PageSpeed build.
The follow-up installs the missing Alpine tool and caches only the native
CI Bazel binary, keyed by architecture, exact container image ID, verified
source archive digest and bootstrap script hash. It still verifies the
cached bytes, native linkage, and version before use. No PageSpeed module
is cached or published.

The new EL PHP profile matrix expands the existing 8.4 SELinux lifecycle
test to all combinations of AlmaLinux 9/10 and PHP 8.3/8.4/8.5. It probes
the exact CLI and HTTP runtime version, rejects unknown modules, checks
SQLite/ionCube independently on two websites, verifies SELinux labels,
reboots, resets the profile and removes both sites. All six jobs [passed](https://github.com/marixdev/mini-panel/actions/runs/52587176823) and remain x86_64 2 GiB disposable QEMU guests, not
low-memory benchmarks or Rocky/CentOS/ARM64 coverage.

The [second native PageSpeed run](https://github.com/marixdev/mini-panel/actions/runs/52587176912)
passed Bazel bootstrap on both CPU architectures, saved the native Bazel
cache on each, and progressed to approximately 2,657/3,217 and 2,776/3,198
build actions (AMD64 and ARM64 respectively). Both failed because the
rules_foreign_cc downloaded CMake executable expected a non-musl loader.
The next run explicitly overrides CMake, Ninja, make, m4, pkg-config,
autoconf and automake with the existing APK-native system tools. It builds
the AV1 (aom) target first so that this failure is detected early. No
PageSpeed artifact or UI capability is offered until complete.

The upgraded metadata fixture now populates legacy mail, MySQL/PostgreSQL,
firewall, audit, notification, background process and cache records and
compares their complete old-column contents. It checks that site identity
generations are unique, persist across repeated database opens, that
unmodified PHP profiles remain inherited, and that the old binary refuses
the newer schema before restoring the old database snapshot. This is only
metadata testing, not a live service rollback. RC binary packaging now
runs for each development-branch push, including test-only changes, so
matching commit provenance remains available alongside Alpine WAF artifacts.

The [expanded upgrade/restore metadata tests](https://github.com/marixdev/mini-panel/actions/runs/52654008080)
passed on both old release tags. The [OpenRC integration](https://github.com/marixdev/mini-panel/actions/runs/52654008072),
[native WAF](https://github.com/marixdev/mini-panel/actions/runs/52654008147)
and [RC packaging](https://github.com/marixdev/mini-panel/actions/runs/52654008222)
also passed on commit `ea830c54`. Native PageSpeed reached the real
system CMake AV1 compile, but AMD64 failed the libaom NASM help-text
check. The next experiment verifies actual NASM -Ox assembly before
applying the narrowly scoped upstream-style help-text workaround to the
pinned AOM source; ARM64 remains unchanged. No production PageSpeed
module is available yet.

## Exact-commit manual-review gate

Updating `docs/experimental/rc-gate-request.txt` starts the release-review
matrix on this branch. The automated read-only `rc-review-gate.yml`
checks the latest run of every required named workflow against the same
head SHA, never treating skipped, cancelled or old results as passing.
Security CI now exercises the complete web/auth/vhost/store/access
packages under the race detector. The gate waits for RC packaging,
security, metadata upgrade, 256/512 MiB booted VM, SQLite platform,
Alpine OpenRC, WAF, WebDAV backup, fresh preview and nginx package tests.
A failed or missing workflow blocks review.

The VPS refresh workflow is now explicitly manual only: it requires
these exact-commit checks and downloads the already tested RC package,
verifying manifest, commit and version rather than rebuilding at deploy
time. Independent SSH host fingerprint, temporary runner key, Alpine lab
marker and stopped-state snapshot/rollback still apply. The optional
PageSpeed experiment is not a manual-review gate, because it is not
offered on Alpine; this does not authorize omitting any agreed feature
from the final release. No live host is touched by the gate itself.

Review readiness is distinct from production readiness. Live upgrade with
existing nginx modules and failure rollback, public Alpine installation,
remaining legacy PHP profile combinations, full live-site backup restore,
and final signing/publication still require validation or explicit scope
decisions. Do not interpret the readiness job as a release approval.

The first widened race run [identified a race in the terminal test fixture](https://github.com/marixdev/mini-panel/actions/runs/52655066355):
its audit-event slice was read by the test while the HTTP handler appended
a close event. The fixture now serializes both reads and writes with a
mutex. The production audit implementation is not implicated by this trace;
the full race run must pass without narrowing the test selection.

The Nginx upgrade script now sends failed module installs, failed pinning,
and failed version commands through rollback, checks the exact old version
and reports an incomplete rollback rather than silently claiming recovery.
The new booted Debian 13 QEMU lab runs the actual signed 1.30.7 package
with both checksum-pinned v1.4.1 modules, injects an invalid local staged
module after the ordinary checksum check to force a real nginx -t rollback,
verifies the restored package, module digests, config, pin, systemd service
and loopback website, then retries the complete 1.30.9 upgrade normally.
The new job is required by the review gate. It uses 1 GiB on x86_64, not
a low-memory benchmark, and does not validate EL/Ubuntu upgrade paths.
Results are pending; no production rollback or VPS has been performed.

The first rollback lab run stopped before boot because an existing Ubuntu
unit test expected the older shell text without failure accounting. The
expectation now requires the rollback error check. The upgrade also creates
a recovery-required marker before changing packages; interrupted upgrades
or incomplete rollbacks refuse to overwrite the original rollback files on
a retry. The marker is removed only after successful restart of the new or
restored nginx. An administrator must inspect retained recovery data before
clearing it after manual recovery.

The OpenRC WordPress recovery lab now deliberately deletes core index.php,
a backed-up website file, and the published database post. The authenticated
restore must recover all three, preserve a newer unrelated file (documented
overlay semantics), pass WordPress core checksums, and serve the original
post again after restarting MariaDB, PHP-FPM and nginx. This is still an
existing-site restore, not an atomic restore or bare-server recovery.
