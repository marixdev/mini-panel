#!/usr/bin/env bash
# Only a disposable local QEMU guest; never an existing server or public listener.
set -euo pipefail
d="${LAB_DIR:?}"
ram=4096
os="${LAB_OS:?}"
arch="${LAB_ARCH:?}"
versions="${LAB_PHP_SET:?}"
case "$versions" in 5.6,7.0,7.1|7.2,7.3,7.4|8.0,8.1,8.2) ;; *) exit 2;; esac
case "$arch" in
  amd64) machine=x86_64; qemu=qemu-system-x86_64;;
  arm64) machine=aarch64; qemu=qemu-system-aarch64;;
  *) exit 2;;
esac
test "$(uname -m)" = "$machine"
case "$os" in
  debian12) id=debian; release=12; codename=bookworm;;
  debian13) id=debian; release=13; codename=trixie;;
  ubuntu22) id=ubuntu; release=22.04; codename=jammy;;
  ubuntu24) id=ubuntu; release=24.04; codename=noble;;
  ubuntu26) id=ubuntu; release=26.04; codename=resolute;;
  el9) id=almalinux; release=9; fingerprint=BF18AC2876178908D6E71267D36CB86CB86B3716;;
  el10) id=almalinux; release=10; fingerprint=EE6DB7B98F5BF5EDD9DA0DE5DEE5C11CC2A1E572;;
  *) exit 2;;
esac
mkdir -p "$d"
cd "$d"
cleanup() {
  if [[ -s qemu.pid ]]; then kill "$(cat qemu.pid)" 2>/dev/null || true; fi
  rm -rf key user-data seed.iso guest.qcow2 gnupg firmware-vars.fd
}
trap cleanup EXIT
fetch() { curl --fail --location --retry 3 --max-time 600 --proto "=https" --proto-redir "=https" "$1" -o "$2"; }
if [[ "$id" == debian ]]; then
  # Exact release cloud images and QCOW2 SHA512 from Debian Cloud Image Finder.
  # Store the decoded 128-character hex digest (no base64 padding ambiguity).
  case "$os/$arch" in
    debian12/amd64) build=20260821-2577; sha=c602f42a374c097bafcbc77c2d034fb06cb8a831d791bcbaa5d043f029874b0c32d41cb72ba8b6d50ccfd64c9b4b0dc9ade5b6e4065712f3eb152338e532721f;;
    debian12/arm64) build=20260712-2537; sha=52eb678130e85a9bf9f3cf4f7181e060fa60a5db45373717474c5ff9305645c5e6cab8b05ca042bcfa7921d2ca29cf9fd2e815f75abe2d168557ad7207af127b;;
    debian13/arm64) build=20260623-2518; sha=fd35e5ec7bd31bc3821ba43135574ac42bdf0ded4dc6e3c8a86995e00b4206db60f2a7782bb9d94188f2b302df782d3afb5b13bdeaba25efe8c39bc51cec83a8;;
    *) exit 2;;
  esac
  image="debian-$release-genericcloud-$arch-$build.qcow2"
  path="/cdimage/cloud/$codename/$build/$image"
  [[ "$sha" =~ ^[0-9a-f]{128}$ ]] || { echo "Invalid pinned Debian SHA512" >&2; exit 1; }
  fetch "https://cloud.debian.org$path" base.qcow2 || fetch "https://cloudfront.debian.net$path" base.qcow2
  printf '%s  base.qcow2\n' "$sha" | sha512sum -c -
elif [[ "$id" == ubuntu ]]; then
  # Canonical's cloud-image signing key, separately pinned by fingerprint.
  fingerprint=D2EB44626FDDC30B513D5BB71A5D6C4C7DB87C81
  mkdir -m 700 gnupg
  export GNUPGHOME="$d/gnupg"
  fetch "https://keyserver.ubuntu.com/pks/lookup?op=get&search=0x$fingerprint" vendor.key
  actual="$(gpg --batch --with-colons --show-keys vendor.key | awk -F: '$1=="pub" {prim=1; next} $1=="fpr" && prim {print $10; prim=0}')"
  test "$actual" = "$fingerprint"
  gpg --batch --import vendor.key
  base="https://cloud-images.ubuntu.com/releases/$codename/release"
  image="ubuntu-$release-server-cloudimg-$arch.img"
  fetch "$base/SHA256SUMS" SHA256SUMS
  fetch "$base/SHA256SUMS.gpg" SHA256SUMS.gpg
  gpg --batch --verify SHA256SUMS.gpg SHA256SUMS
  sha="$(awk -v f="$image" '($2==f || $2=="*"f) && length($1)==64 {print $1}' SHA256SUMS)"
  [[ "$sha" =~ ^[0-9a-fA-F]{64}$ ]] || { echo "Missing or ambiguous signed SHA256 for $image" >&2; exit 1; }
  fetch "$base/$image" base.qcow2
  printf '%s  base.qcow2\n' "$sha" | sha256sum -c -
else
  # AlmaLinux signed cloud checksum and vendor release key.
  base="https://repo.almalinux.org/almalinux/$release/cloud/$machine/images"
  image="AlmaLinux-$release-GenericCloud-latest.$machine.qcow2"
  fetch "https://repo.almalinux.org/almalinux/RPM-GPG-KEY-AlmaLinux-$release" vendor.key
  mkdir -m 700 gnupg
  export GNUPGHOME="$d/gnupg"
  actual="$(gpg --batch --with-colons --show-keys vendor.key | awk -F: '$1=="pub" {prim=1; next} $1=="fpr" && prim {print $10; prim=0}')"
  test "$actual" = "$fingerprint"
  gpg --batch --import vendor.key
  fetch "$base/CHECKSUM" CHECKSUM
  if fetch "$base/CHECKSUM.asc" CHECKSUM.asc; then
    gpg --batch --verify CHECKSUM.asc CHECKSUM
    cp CHECKSUM verified-checksums
  else
    gpg --batch --output verified-checksums --decrypt CHECKSUM
  fi
  sha="$(awk -v f="$image" '($2==f || $2=="*"f) && length($1)==64 {print $1} $1=="SHA256" && $2=="("f")" && $3=="=" && length($4)==64 {print $4}' verified-checksums)"
  [[ "$sha" =~ ^[0-9a-fA-F]{64}$ ]]
  fetch "$base/$image" base.qcow2
  printf '%s  base.qcow2\n' "$sha" | sha256sum -c -
fi
qemu-img info base.qcow2
qemu-img create -f qcow2 -F qcow2 -b "$d/base.qcow2" guest.qcow2 20G
ssh-keygen -q -t ed25519 -N '' -f key
pub="$(cat key.pub)"
# Random, unknown root password hash only to unlock the root account for key authentication.
hash="$(openssl rand -hex 32 | openssl passwd -6 -stdin)"
cat >user-data <<EOF
#cloud-config
hostname: mpn-qemu-lab
disable_root: false
ssh_pwauth: false
users:
  - name: root
    shell: /bin/sh
    lock_passwd: false
    passwd: '$hash'
    ssh_authorized_keys:
      - $pub
runcmd:
  - [ mkdir, -p, /root/mpn-vm-lab ]
  - [ sh, -ec, 'printf "mpn-qemu-disposable\n" > /root/mpn-vm-lab/marker' ]
  - [ touch, /root/mpn-vm-lab/cloud-ready ]
EOF
printf 'instance-id: mpn-qemu-%s-%s\nlocal-hostname: mpn-qemu-lab\n' "$os" "$ram" >meta-data
cloud-localds seed.iso user-data meta-data
if [[ -r /dev/kvm && -w /dev/kvm ]]; then
  accel=(-accel kvm -cpu host)
elif [[ "$arch" == arm64 ]]; then
  # Use a conventional ARMv8.2 CPU rather than exposing every emulated
  # extension of -cpu max to recent guest kernels under TCG.
  accel=(-accel tcg,thread=multi -cpu neoverse-n1)
else
  accel=(-accel tcg,thread=multi -cpu max)
fi
firmware=()
seed=(-drive file="$d/seed.iso",format=raw,media=cdrom,readonly=on)
if [[ "$arch" == arm64 ]]; then
  test -f /usr/share/AAVMF/AAVMF_CODE.fd
  cp /usr/share/AAVMF/AAVMF_VARS.fd firmware-vars.fd
  firmware=(-machine virt -drive if=pflash,format=raw,unit=0,readonly=on,file=/usr/share/AAVMF/AAVMF_CODE.fd -drive if=pflash,format=raw,unit=1,file="$d/firmware-vars.fd")
  seed=(-drive file="$d/seed.iso",format=raw,if=virtio,readonly=on)
fi
echo "QEMU_ACCEL=${accel[*]} arch=$arch os=$os versions=$versions"
opts=(-i "$d/key" -o IdentitiesOnly=yes -o BatchMode=yes -o ConnectTimeout=30 -o ServerAliveInterval=30 -o ServerAliveCountMax=20 -o StrictHostKeyChecking=accept-new -o UserKnownHostsFile="$d/known_hosts" -p 2222)
guest() { ssh -n "${opts[@]}" root@127.0.0.1 "$@"; }
boot() {
  local mib="$1" phase="$2"
  rm -f qemu.pid
  # Boot from signed local disk; no NIC PXE option ROM is needed.
  "$qemu" "${firmware[@]}" "${accel[@]}" -m "$mib" -smp 2 -no-reboot -display none \
    -serial "file:$d/serial-$phase.log" -pidfile "$d/qemu.pid" -daemonize \
    -drive file="$d/guest.qcow2",format=qcow2,if=virtio \
    "${seed[@]}" \
    -netdev user,id=net0,hostfwd=tcp:127.0.0.1:2222-:22 -device virtio-net-pci,netdev=net0,romfile=
  local deadline=$((SECONDS + 1200))
  if [[ "$arch" == arm64 ]]; then deadline=$((SECONDS + 1800)); fi
  while (( SECONDS < deadline )); do
    if ! test -s qemu.pid || ! kill -0 "$(cat qemu.pid)" 2>/dev/null; then
      echo "QEMU exited during $phase" >&2
      break
    fi
    # The persistent marker by itself is not a reboot readiness signal.
    # Wait for systemd startup jobs to settle, but keep degraded status
    # visible: actual service and HTTP checks below still have to pass.
    if timeout 45 ssh -n "${opts[@]}" root@127.0.0.1 'test -f /root/mpn-vm-lab/cloud-ready && case "$(systemctl is-system-running 2>/dev/null)" in running|degraded) exit 0;; *) exit 1;; esac' 2>/dev/null; then
      echo "GUEST_BOOT_PASS configured_mib=$mib phase=$phase"; return 0
    fi
    sleep 5
  done
  guest "test -f /root/mpn-vm-lab/cloud-ready" || true
  tail -100 "$d/serial-$phase.log" || true
  return 1
}
shutdown_guest() {
  local pid
  pid="$(cat qemu.pid)"
  # The disposable guest can have an unattended-upgrade block inhibitor.
  # Wait for package work, then perform a real systemd poweroff; never
  # kill QEMU as a substitute for a successful reboot.
  guest 'set -eu; test "$(cat /root/mpn-vm-lab/marker)" = mpn-qemu-disposable
    systemd-inhibit --list || true
    for i in $(seq 1 120); do
      if ! systemctl is-active --quiet apt-daily.service apt-daily-upgrade.service; then break; fi
      sleep 5
    done
    if systemctl is-active --quiet apt-daily.service apt-daily-upgrade.service; then echo "APT still active" >&2; exit 1; fi
    sync
    systemctl -i poweroff' || true
  for i in $(seq 1 120); do
    if [[ ! -e qemu.pid ]] || ! kill -0 "$pid" 2>/dev/null; then return 0; fi
    sleep 2
  done
  echo 'Guest did not power off cleanly' >&2
  return 1
}
# This is a platform/SELinux lifecycle test, not a minimum RAM benchmark.
boot "$ram" cloudprep
# Some cloud images return nonzero even after completing runcmd. Record the
# detailed status and independently verify the provisioned disposable guest.
cloud_rc=0
guest 'cloud-init status --wait' >cloud-init.log 2>&1 || cloud_rc=$?
guest 'cloud-init status --long' >>cloud-init.log 2>&1 || true
cat cloud-init.log
echo "CLOUD_INIT_EXIT=$cloud_rc"
grep -Eq '^status: (done|degraded done)$' cloud-init.log
guest 'set -eu; test "$(cat /root/mpn-vm-lab/marker)" = mpn-qemu-disposable; test -f /root/mpn-vm-lab/cloud-ready; test "$(hostname)" = mpn-qemu-lab; test -s /root/.ssh/authorized_keys'
echo CLOUD_PREP_VERIFIED
# Avoid nondeterministic apt auto-upgrades during this isolated test.
if [[ "$id" == ubuntu || "$id" == debian ]]; then
  guest 'systemctl mask --now apt-daily.timer apt-daily-upgrade.timer; printf "Acquire::Retries \"5\";\nAcquire::http::Timeout \"90\";\nAcquire::https::Timeout \"90\";\n" > /etc/apt/apt.conf.d/99-mpn-ci-retries'
fi
guest 'set -eu; if [ -d /etc/cloud ]; then touch /etc/cloud/cloud-init.disabled; fi; if command -v rc-update >/dev/null; then for svc in cloud-init-local cloud-init cloud-config cloud-final cloud-init-main; do rc-update del "$svc" boot 2>/dev/null || true; rc-update del "$svc" default 2>/dev/null || true; done; fi; sync'
# Stream the binaries via SSH, avoiding dependencies on the guest SFTP/scp server.
for f in mpn "$GITHUB_WORKSPACE/scripts/ci/legacy-php-platform-guest.sh"; do
  name="$(basename "$f")"
  sha="$(sha256sum "$f" | cut -d' ' -f1)"
  ssh "${opts[@]}" root@127.0.0.1 "umask 077; cat > /root/mpn-vm-lab/$name" < "$f"
  guest "cd /root/mpn-vm-lab && printf '%s  %s\\n' '$sha' '$name' | sha256sum -c - && chmod 700 '$name'"
done
echo GUEST_FILES_COPIED
shutdown_guest
boot "$ram" install
guest "bash /root/mpn-vm-lab/legacy-php-platform-guest.sh prepare $id $release $machine $versions" 2>&1 | tee install.log
IFS=, read -r -a tests <<< "$versions"
for version in "${tests[@]}"; do
  guest "bash /root/mpn-vm-lab/legacy-php-platform-guest.sh configure $id $release $machine $version" 2>&1 | tee -a install.log
done
bootid="$(guest cat /proc/sys/kernel/random/boot_id)"
shutdown_guest
boot "$ram" verify
test "$(guest cat /proc/sys/kernel/random/boot_id)" != "$bootid"
for version in "${tests[@]}"; do
  guest "bash /root/mpn-vm-lab/legacy-php-platform-guest.sh verify $id $release $machine $version" 2>&1 | tee -a verify.log
  grep -Fxq "LEGACY_PHP_PLATFORM_PASS os=$id release=$release arch=$machine php=$version" verify.log
done
shutdown_guest
