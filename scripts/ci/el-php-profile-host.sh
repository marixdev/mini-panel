#!/usr/bin/env bash
# Only a disposable local QEMU guest; never an existing server or public listener.
set -euo pipefail
d="${LAB_DIR:?}"
ram=2048
os="${LAB_OS:?}"
version="${LAB_PHP:?}"
case "$version" in 5.6|7.0|7.1|7.2|7.3|7.4|8.0|8.1|8.2|8.3|8.4|8.5) ;; *) exit 2;; esac
case "$os" in
  el9) major=9; fingerprint=BF18AC2876178908D6E71267D36CB86CB86B3716;;
  el10) major=10; fingerprint=EE6DB7B98F5BF5EDD9DA0DE5DEE5C11CC2A1E572;;
  *) exit 2;;
esac
mkdir -p "$d"
cd "$d"
cleanup() {
  if [[ -s qemu.pid ]]; then kill "$(cat qemu.pid)" 2>/dev/null || true; fi
  rm -rf key user-data seed.iso guest.qcow2 gnupg
}
trap cleanup EXIT
# Official AlmaLinux cloud image, verified against the signed vendor checksum
# and the vendor-published release key fingerprint.
base="https://repo.almalinux.org/almalinux/$major/cloud/x86_64/images"
image="AlmaLinux-$major-GenericCloud-latest.x86_64.qcow2"
fetch() { curl --fail --location --retry 3 --max-time 600 --proto "=https" --proto-redir "=https" "$1" -o "$2"; }
fetch "https://repo.almalinux.org/almalinux/RPM-GPG-KEY-AlmaLinux-$major" vendor.key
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
else
  accel=(-accel tcg,thread=multi -cpu max)
fi
echo "QEMU_ACCEL=${accel[*]}"
opts=(-i "$d/key" -o IdentitiesOnly=yes -o BatchMode=yes -o ConnectTimeout=5 -o StrictHostKeyChecking=accept-new -o UserKnownHostsFile="$d/known_hosts" -p 2222)
guest() { ssh -n "${opts[@]}" root@127.0.0.1 "$@"; }
boot() {
  local mib="$1" phase="$2"
  rm -f qemu.pid
  qemu-system-x86_64 "${accel[@]}" -m "$mib" -smp 2 -no-reboot -display none \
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
guest 'set -eu; if [ -d /etc/cloud ]; then touch /etc/cloud/cloud-init.disabled; fi; if command -v rc-update >/dev/null; then for svc in cloud-init-local cloud-init cloud-config cloud-final cloud-init-main; do rc-update del "$svc" boot 2>/dev/null || true; rc-update del "$svc" default 2>/dev/null || true; done; fi; sync'
# Stream the binaries via SSH, avoiding dependencies on the guest SFTP/scp server.
for f in mpn "$GITHUB_WORKSPACE/scripts/ci/el-php-profile-guest.sh"; do
  name="$(basename "$f")"
  sha="$(sha256sum "$f" | cut -d' ' -f1)"
  ssh "${opts[@]}" root@127.0.0.1 "umask 077; cat > /root/mpn-vm-lab/$name" < "$f"
  guest "cd /root/mpn-vm-lab && printf '%s  %s\\n' '$sha' '$name' | sha256sum -c - && chmod 700 '$name'"
done
echo GUEST_FILES_COPIED
shutdown_guest
boot "$ram" install
guest "bash /root/mpn-vm-lab/el-php-profile-guest.sh install $major $version" 2>&1 | tee install.log
bootid="$(guest cat /proc/sys/kernel/random/boot_id)"
shutdown_guest
boot "$ram" verify
test "$(guest cat /proc/sys/kernel/random/boot_id)" != "$bootid"
guest "bash /root/mpn-vm-lab/el-php-profile-guest.sh verify $major $version" 2>&1 | tee verify.log
grep -Fxq "EL_PHP_PROFILE_PASS major=$major php=$version selinux=Enforcing" verify.log
shutdown_guest
