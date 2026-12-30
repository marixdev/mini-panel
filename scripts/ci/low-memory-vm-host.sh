#!/usr/bin/env bash
# Only a disposable local QEMU guest; never an existing server or public listener.
set -euo pipefail
d="${LAB_DIR:?}"
ram="${LAB_RAM:?}"
os="${LAB_OS:?}"
swap_mode="${LAB_SWAP:-none}"
case "$swap_mode" in none) ;; persistent) test "$ram" = 128;; *) exit 2;; esac
mode="${LAB_MODE:-memory}"
case "$mode" in
  memory) case "$ram" in 128|256|512) ;; *) exit 2;; esac; case "$os" in alpine|debian) ;; *) exit 2;; esac;;
  nginx-upgrade) test "$os" = debian && test "$ram" = 1024 && test "$swap_mode" = none;;
  debian-php-profile) test "$os" = debian && test "$ram" = 2048 && test "$swap_mode" = none; case "${LAB_PHP:?}" in 5.6|7.0|7.1|7.2|7.3|7.4|8.0|8.1|8.2) ;; *) exit 2;; esac;;
  *) exit 2;;
esac
mkdir -p "$d"
cd "$d"
cleanup() {
  if [[ -s qemu.pid ]]; then kill "$(cat qemu.pid)" 2>/dev/null || true; fi
  rm -f key user-data seed.iso guest.qcow2
}
trap cleanup EXIT
if [[ "$os" == alpine ]]; then
  url=https://cdn.alpinelinux.org/v3.25/releases/cloud/alpine-3.25.1-x86_64-cloudinit-r0.qcow2
  curl --fail --location --retry 3 --max-time 600 "$url" -o base.qcow2
  curl --fail --location --retry 3 --max-time 60 "$url.sha512" -o base.sha512
  sha="$(grep -Eo '[0-9a-fA-F]{128}' base.sha512 | head -n 1)"
  test ${#sha} = 128
  printf '%s  base.qcow2\n' "$sha" | sha512sum -c -
else
  url=https://cloud.debian.org/cdimage/cloud/trixie/20261001-2618/debian-13-genericcloud-amd64-20261001-2618.qcow2
  if ! curl --fail --location --retry 3 --max-time 600 "$url" -o base.qcow2; then
    curl --fail --location --retry 3 --max-time 600 "${url/https:\/\/cloud.debian.org/https:\/\/cloudfront.debian.net}" -o base.qcow2
  fi
  # Official image finder SHA512, pinned by digest.
  sha="$(printf '%s' '9G8GcablvexSkauJcrri8Q5UCML2SnQHjxHvwvBqQ2qdAxPtUOBHJULuq/eA6ffHkqwKMUxsIFB/zZ/YG0aMPQ==' | base64 -d | od -An -v -t x1 | tr -d ' \n')"
  printf '%s  base.qcow2\n' "$sha" | sha512sum -c -
fi
qemu-img create -f qcow2 -F qcow2 -b "$d/base.qcow2" guest.qcow2 8G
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
else
  accel=(-accel tcg,thread=multi -cpu max)
fi
echo "QEMU_ACCEL=${accel[*]}"
opts=(-i "$d/key" -o IdentitiesOnly=yes -o BatchMode=yes -o ConnectTimeout=5 -o StrictHostKeyChecking=accept-new -o UserKnownHostsFile="$d/known_hosts" -p 2222)
guest() { ssh -n "${opts[@]}" root@127.0.0.1 "$@"; }
boot() {
  local mib="$1" phase="$2"
  rm -f qemu.pid
  qemu-system-x86_64 "${accel[@]}" -m "$mib" -smp 1 -no-reboot -display none \
    -serial "file:$d/serial-$phase.log" -pidfile "$d/qemu.pid" -daemonize \
    -drive file="$d/guest.qcow2",format=qcow2,if=virtio \
    -drive file="$d/seed.iso",format=raw,media=cdrom,readonly=on \
    -netdev user,id=net0,hostfwd=tcp:127.0.0.1:2222-:22 -device virtio-net-pci,netdev=net0
  for i in $(seq 1 150); do
    if guest 'test -f /root/mpn-vm-lab/cloud-ready' 2>/dev/null; then
      echo "GUEST_BOOT_PASS configured_mib=$mib phase=$phase"; return 0
    fi
    sleep 4
  done
  guest "test -f /root/mpn-vm-lab/cloud-ready" || true
  tail -100 "$d/serial-$phase.log" || true
  return 1
}
shutdown_guest() {
  local pid
  pid="$(cat qemu.pid)"
  guest 'sync; poweroff' || true
  for i in $(seq 1 60); do
    if [[ ! -e qemu.pid ]] || ! kill -0 "$pid" 2>/dev/null; then return 0; fi
    sleep 2
  done
  echo 'Guest did not power off cleanly' >&2
  return 1
}
# Only cloud image initialization uses extra RAM. Candidate installation and workload
# are always booted at the requested physical guest RAM.
boot 1024 cloudprep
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
guest 'set -eu; if [ -d /etc/cloud ]; then touch /etc/cloud/cloud-init.disabled; fi; if command -v rc-update >/dev/null; then for svc in cloud-init-local cloud-init cloud-config cloud-final cloud-init-main; do rc-update del "$svc" boot 2>/dev/null || true; rc-update del "$svc" default 2>/dev/null || true; done; fi; sync'
# Stream the binaries via SSH, avoiding dependencies on the guest SFTP/scp server.
if [[ "$mode" == nginx-upgrade ]]; then
  files=(nginx-upgrade.test)
elif [[ "$mode" == debian-php-profile ]]; then
  files=(mpn "$GITHUB_WORKSPACE/scripts/ci/debian-php-profile-guest.sh")
else
  files=(mpn apply "$GITHUB_WORKSPACE/scripts/ci/low-memory-vm-guest.sh")
fi
for f in "${files[@]}"; do
  name="$(basename "$f")"
  sha="$(sha256sum "$f" | cut -d' ' -f1)"
  ssh "${opts[@]}" root@127.0.0.1 "umask 077; cat > /root/mpn-vm-lab/$name" < "$f"
  guest "cd /root/mpn-vm-lab && printf '%s  %s\\n' '$sha' '$name' | sha256sum -c - && chmod 700 '$name'"
done
echo GUEST_FILES_COPIED
shutdown_guest
if [[ "$mode" == nginx-upgrade ]]; then
  boot "$ram" nginx-upgrade
  guest "MPN_NGINX_ROLLBACK_LAB=1 /root/mpn-vm-lab/nginx-upgrade.test -test.run ^TestNginxUpgradeRollbackBootedLab\$ -test.v -test.timeout=35m" 2>&1 | tee nginx-upgrade.log
  grep -Fq NGINX_REAL_PACKAGE_ROLLBACK_PASS nginx-upgrade.log
  grep -Fq NGINX_REAL_PACKAGE_UPGRADE_PASS nginx-upgrade.log
  shutdown_guest
  exit 0
fi
if [[ "$mode" == debian-php-profile ]]; then
  boot "$ram" install
  guest "bash /root/mpn-vm-lab/debian-php-profile-guest.sh install 13 $LAB_PHP" 2>&1 | tee install.log
  bootid="$(guest cat /proc/sys/kernel/random/boot_id)"
  shutdown_guest
  boot "$ram" verify
  test "$(guest cat /proc/sys/kernel/random/boot_id)" != "$bootid"
  guest "bash /root/mpn-vm-lab/debian-php-profile-guest.sh verify 13 $LAB_PHP" 2>&1 | tee verify.log
  grep -Fxq "DEBIAN_PHP_PROFILE_PASS major=13 php=$LAB_PHP" verify.log
  shutdown_guest
  exit 0
fi
boot "$ram" install
guest "sh /root/mpn-vm-lab/low-memory-vm-guest.sh install $ram $swap_mode" 2>&1 | tee install.log
bootid="$(guest cat /proc/sys/kernel/random/boot_id)"
shutdown_guest
boot "$ram" verify
test "$(guest cat /proc/sys/kernel/random/boot_id)" != "$bootid"
guest "sh /root/mpn-vm-lab/low-memory-vm-guest.sh verify $ram $swap_mode" 2>&1 | tee verify.log
grep -Fxq "VM_PROFILE_PASS ram=$ram swap=$swap_mode" verify.log
shutdown_guest
