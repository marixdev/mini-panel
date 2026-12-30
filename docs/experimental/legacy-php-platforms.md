# Remaining legacy PHP platform verification

The EL AMD64 nine-version matrix passed 18/18 on AlmaLinux 9/10
(run 52662353371). The Debian 13 AMD64 nine-version matrix passed 9/9
(run 52662626400). This separate experiment extends the same candidate to
Debian 12 AMD64/ARM64, Debian 13 ARM64, Ubuntu 22.04/24.04/26.04 on both
architectures, and AlmaLinux 9/10 ARM64. The 33 guest jobs each install
three legacy PHP versions together, configure two sites per runtime,
reboot the guest and verify profile isolation/reset/removal. Native
runner architecture is asserted; QEMU uses KVM when available or native
TCG otherwise. These 4 GiB guests test runtime compatibility, not RAM
minimums. No external VPS is provisioned and no public release is made.

Debian images are pinned to QCOW2 SHA512 from the Cloud Image Finder:
https://cloud-image-finder.debian.net/i/debian-12-genericcloud-amd64-20260821-2577
https://cloud-image-finder.debian.net/i/debian-12-genericcloud-arm64-20260712-2537
https://cloud-image-finder.debian.net/i/debian-13-genericcloud-arm64-20260623-2518
Ubuntu checksums are signed by the Canonical cloud-image key (fingerprint
D2EB44626FDDC30B513D5BB71A5D6C4C7DB87C81); AlmaLinux checksums by the
existing pinned vendor keys. Image/download failures are not counted as
PHP passes. A missing vendor loader is not treated as installable;
a runtime with no tested controllable optional module fails explicitly.
The tested RC branch is unchanged. Do not merge all legacy support until
the relevant matrices and regression checks are verified.

## First-run infrastructure fixes

Run 52663938495 failed before PHP configuration: Debian unpadded SHA512
base64 decoding, Ubuntu numeric-release cloud image filenames not matched,
and ARM64 QEMU missing the optional PXE efi-virtio.rom. The exact Debian
SHA512 values are now stored as hex (64 bytes, checked locally), Ubuntu
selects ubuntu-<release>-server-cloudimg-<arch>.img from signed checksums,
and the NIC PXE ROM is disabled because the guest boots from its local
verified disk. No checksum/PGP verification was bypassed. The full native
matrix must pass again; these infrastructure fixes are not PHP passes.
