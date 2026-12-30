# EL legacy PHP profile experiment

This branch is deliberately isolated from the RC under review. It permits
legacy EL runtimes to enter the existing per-site module catalog and
validated systemd profile path. No package or release publication is
intended. Tests start with representative PHP 5.6, 7.3 (custom runtime),
7.4, 8.0 and 8.2 (Remi) on enforcing AlmaLinux 9 and 10 x86_64. The fixture
selects only modules proven dynamically controllable by the catalog, then
checks two independent websites, shared CLI, reboot, socket/SELinux labels,
reset and deletion. Missing optional vendor loaders are not manufactured;
if no tested module can be changed the job fails explicitly. PHP 7.0–7.2,
8.1, ARM64 and Debian/Ubuntu legacy still need coverage before enabling all
legacy versions. Do not merge these changes into the release candidate
merely because the workflow starts or a subset passes.

## ARM64 compatibility boundary

On enforcing AlmaLinux 9/10, the pinned legacy AArch64 ionCube shared
objects with ELF text relocations fail inside the PHP-FPM systemd domain
even with the exact textrel label. The loader remains staged and disabled;
the site catalog reports no compatible loader, and a request to enable it
must fail without switching either website's runtime. PHP itself continues
to work. No SELinux executable-memory boolean is changed.

The native lifecycle test now records IONCUBE_UNSUPPORTED_TEXTREL for
that independently verified ELF condition. When a runtime has no other
tested dynamically controllable module (such as built-in SQLite), it runs
the baseline website/reboot/delete lifecycle and emits
LEGACY_PHP_BASELINE_REBOOT_PASS, not LEGACY_PHP_EXTENSION_PROFILE_PASS.
The platform marker confirms the tested lifecycle, not vendor loader
compatibility. Do not advertise ionCube support for those combinations
until the vendor supplies a compatible loader and the full profile test
passes. On other combinations the original extension and reboot checks
remain mandatory.
