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
