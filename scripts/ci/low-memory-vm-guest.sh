#!/bin/sh
# Root inside a new, marked disposable QEMU guest only.
set -eu
test "$(id -u)" = 0
test "$(cat /root/mpn-vm-lab/marker)" = mpn-qemu-disposable
test ! -e /.dockerenv
test "$(hostname)" = mpn-qemu-lab
phase="${1:?}"
ram="${2:?}"
swap_mode="${3:-none}"
case "$swap_mode" in none) ;; persistent) test "$ram" = 128;; *) exit 2;; esac
echo "SWAP_MODE=$swap_mode"
case "$phase" in install|verify) ;; *) exit 2;; esac
case "$ram" in 128|256|512) ;; *) exit 2;; esac
. /etc/os-release
case "$ID" in alpine|debian) ;; *) exit 2;; esac
test "$(uname -m)" = x86_64
awk -v ram="$ram" '/^MemTotal:/ {print "GUEST_RAM_KIB",$2; if (ram==128 && ($2<65536 || $2>131072)) exit 1; if (ram==256 && ($2<196608 || $2>262144)) exit 1; if (ram==512 && ($2<458752 || $2>524288)) exit 1; seen=1} END {if (!seen) exit 1}' /proc/meminfo
echo "OS=$ID VERSION=$VERSION_ID DMI=$(cat /sys/class/dmi/id/product_name 2>/dev/null || true)"
echo "BOOT_ID=$(cat /proc/sys/kernel/random/boot_id)"
snapshot() {
  awk -v stage="$1" '
  $1=="MemTotal:"{t=$2} $1=="MemAvailable:"{a=$2} $1=="SwapTotal:"{st=$2} $1=="SwapFree:"{sf=$2}
  END{printf "MEMORY stage=%s total_mib=%.2f available_mib=%.2f used_mib=%.2f swap_total_mib=%.2f swap_used_mib=%.2f\n",stage,t/1024,a/1024,(t-a)/1024,st/1024,(st-sf)/1024}' /proc/meminfo
  awk '/^oom_kill / {print "OOM_KILL_COUNT",$2}' /proc/vmstat
  for p in /proc/[0-9]*/smaps_rollup; do
    pid="${p%/smaps_rollup}"; pid="${pid##*/}"
    [ "$(cat "/proc/$pid/comm" 2>/dev/null || true)" = mpn ] || continue
    awk -v pid="$pid" '/^Pss:/ {print "MPN_PSS_KIB pid="pid,$2}' "$p" 2>/dev/null || true
  done
}
oom() { awk '/^oom_kill /{print $2}' /proc/vmstat; }
# Preserve evidence from the original failing boot; never restart a service
# until the first failure has been recorded. This runs only in the disposable guest.
diagnose() (
  set +e
  echo "=== MPN_VM_FAILURE phase=$phase ram=$ram os=$ID ==="
  snapshot failure
  date -u
  uptime
  if [ "$ID" = alpine ]; then
    rc-status -a
    for svc in mpn-root mpn-web mpn-ssh nginx php-fpm84 mariadb; do
      echo "--- $svc ---"
      rc-service "$svc" status
    done
    rc-update show -v
    ls -l /etc/runlevels/default /etc/init.d/mpn-root /etc/init.d/mpn-web /run/openrc /lib/rc/cache
    if command -v rc-depend >/dev/null; then rc-depend mpn-root mpn-web || true; fi
    for cache in /run/openrc/deptree /lib/rc/cache/deptree; do
      if [ -f "$cache" ]; then echo "--- $cache ---"; grep -E 'mpn-(root|web|ssh)' "$cache"; fi
    done
  else
    systemctl --no-pager --full status mpn-root mpn-web.socket mpn-web nginx php8.4-fpm mariadb
    journalctl --no-pager -b -n 80 -u mpn-root -u mpn-web -u nginx -u php8.4-fpm
  fi
  echo '--- processes, socket paths and groups ---'
  ps aux
  ls -ld /run /run/mpn /run/mpn-web /run/php /run/php-fpm84
  ls -l /run/mpn/root.sock /run/mpn-web/web.sock /run/php-fpm84/mpn-site-labphp.sock
  id nginx
  id www-data
  id mpn-web
  grep -E 'mpn|php|nginx' /proc/net/unix
  echo '--- frontend HTTP and direct upstream HTTP ---'
  curl --noproxy '*' -ksS -o /dev/null -w 'FRONTEND_STATUS=%{http_code}\n' --max-time 5 https://127.0.0.1:2610/login
  curl --noproxy '*' -sS --unix-socket /run/mpn-web/web.sock -o /dev/null -w 'ROOT_UPSTREAM_STATUS=%{http_code}\n' --max-time 5 http://localhost/login
  for account in nginx www-data; do
    if id "$account" >/dev/null 2>&1; then
      runuser -u "$account" -- curl --noproxy '*' -sS --unix-socket /run/mpn-web/web.sock -o /dev/null -w 'WORKER_UPSTREAM_STATUS=%{http_code}\n' --max-time 5 http://localhost/login
    fi
  done
  echo '--- bounded service logs ---'
  for f in /var/log/mpn-root.log /var/log/mpn-web.log /var/log/mpn-ssh.log /var/log/nginx/error.log /var/log/php84/error.log /var/log/php8.4-fpm.log /var/log/rc.log /var/log/messages; do
    if [ -f "$f" ]; then echo "--- $f ---"; tail -n 70 "$f"; fi
  done
  dmesg | tail -n 50
  echo '=== MPN_VM_FAILURE_END ==='
)
trap 'rc=$?; if [ "$rc" -ne 0 ]; then diagnose >&2; fi; exit "$rc"' EXIT
wait_panel() {
  for i in $(seq 1 60); do
    if curl --noproxy '*' -kfsS --max-time 5 https://127.0.0.1:2610/login >/dev/null; then return 0; fi
    sleep 1
  done
  return 1
}
if [ "$phase" = install ]; then
  snapshot bare_os
  # Real swap is allowed for installation only. Do not fake capacity or swap accounting.
  swapoff -a
  dd if=/dev/zero of=/root/mpn-vm-lab/install.swap bs=1M count=1024
  chmod 600 /root/mpn-vm-lab/install.swap
  mkswap /root/mpn-vm-lab/install.swap >/dev/null
  swapon /root/mpn-vm-lab/install.swap
  before="$(oom)"
  if [ "$ID" = alpine ]; then
    # OpenRC boot logging is enabled in this disposable guest for reboot evidence.
    printf '\nrc_logger="YES"\nrc_log_path="/var/log/rc.log"\n' >> /etc/rc.conf
    /root/mpn-vm-lab/apply /root/mpn-vm-lab/mpn
    rm -f /etc/nginx/http.d/default.conf
    php=php84
    pool=/etc/php84/php-fpm.d/mpn-site-labphp.conf
  else
    /root/mpn-vm-lab/mpn plan -apply -panel -php "$(if [ "$ram" = 128 ]; then echo none; else echo 8.4; fi)" -engine "$(if [ "$ram" = 512 ]; then echo mariadb; else echo none; fi)" -pma=false
    php=php8.4
    pool=/etc/php/8.4/fpm/pool.d/labphp.conf
  fi
  if [ "$ram" = 128 ]; then
    # The tiny tier must neither install PHP/database software nor permit it.
    for key in php-8.4 sqlite mariadb; do
      if mpn services install -key "$key" -apply >/root/mpn-vm-lab/blocked.log 2>&1; then
        echo "tiny install was allowed: $key" >&2; exit 1
      fi
      grep -Fq 'service unavailable on this memory profile' /root/mpn-vm-lab/blocked.log
    done
    for bin in php84 php8.4 mariadbd; do
      if command -v "$bin" >/dev/null; then echo "unexpected tiny-tier binary: $bin" >&2; exit 1; fi
    done
    mpn site add -name labstatic -kind static -host labstatic.test -user labstatic
    mpn site apply -name labstatic -apply
    printf '42\n' >/home/labstatic/htdocs/probe.txt
    chown labstatic:labstatic /home/labstatic/htdocs/probe.txt
    chmod 644 /home/labstatic/htdocs/probe.txt
    echo TINY_POLICY_PASS
  else
  command -v sqlite3 >/dev/null || mpn services install -key sqlite -apply
  "$php" -r 'exit(class_exists("SQLite3") && in_array("sqlite",PDO::getAvailableDrivers()) ? 0 : 1);'
  mpn site add -name labphp -kind php -php 8.4 -host labphp.test -user labphp
  mpn site apply -name labphp -apply
  if [ "$ram" = 256 ]; then
    grep -Fx 'pm.max_children = 1' "$pool"
    grep -Fx 'php_admin_value[memory_limit] = 64M' "$pool"
    if mpn services install -key mariadb -apply >/root/mpn-vm-lab/blocked.log 2>&1; then echo 'database install was allowed' >&2; exit 1; fi
    grep -Fq 'service unavailable on this memory profile' /root/mpn-vm-lab/blocked.log
    echo BLOCKED_DATABASE_PASS
    if [ "$ID" = alpine ] || [ "$ID" = debian ]; then
      if mpn site extensions -name labphp -php 8.4 -extension sqlite3=false -apply >/root/mpn-vm-lab/blocked.log 2>&1; then
        echo 'independent PHP master was allowed at 256 MiB' >&2; exit 1
      fi
      grep -Fq 'require at least the 512 MiB tier' /root/mpn-vm-lab/blocked.log
      echo COMPACT_EXTENSION_POLICY_PASS
    fi
    sqlite3 /home/labphp/data.sqlite 'CREATE TABLE sample(id INT); INSERT INTO sample VALUES (42);'
    chown labphp:labphp /home/labphp/data.sqlite
    chmod 600 /home/labphp/data.sqlite
    cat >/home/labphp/htdocs/probe.php <<'PHP'
<?php
$db = new SQLite3('/home/labphp/data.sqlite', SQLITE3_OPEN_READONLY);
echo $db->querySingle('SELECT id FROM sample');
PHP
  else
    grep -Fx 'pm.max_children = 2' "$pool"
    grep -Fx 'php_admin_value[memory_limit] = 128M' "$pool"
    mariadb -N -e 'SELECT @@max_connections' | grep -Fx 20
    mariadb -e "CREATE DATABASE labphp; CREATE TABLE labphp.sample(id INT); INSERT INTO labphp.sample VALUES(42); CREATE USER 'labphp'@'127.0.0.1' IDENTIFIED BY 'disposable-vm-only'; GRANT SELECT ON labphp.* TO 'labphp'@'127.0.0.1';"
    cat >/home/labphp/htdocs/probe.php <<'PHP'
<?php
$db = new mysqli('127.0.0.1','labphp','disposable-vm-only','labphp');
echo $db->query('SELECT id FROM sample')->fetch_row()[0];
PHP
  fi
  chown labphp:labphp /home/labphp/htdocs/probe.php
  chmod 644 /home/labphp/htdocs/probe.php
  if [ "$ram" = 512 ]; then
    # Measure the additional master in a real booted guest. The main
    # website keeps the same MariaDB workload, the second shares PHP 8.4.
    mpn site add -name labpeer -kind php -php 8.4 -host labpeer.test -user labpeer
    mpn site apply -name labpeer -apply
    for u in labphp labpeer; do
      printf '%s\n' '<?php echo class_exists("SQLite3") ? "on" : "off";' >"/home/$u/htdocs/ext.php"
      chown "$u:$u" "/home/$u/htdocs/ext.php"
      chmod 644 "/home/$u/htdocs/ext.php"
    done
    mpn site extensions -name labphp -php 8.4 -extension sqlite3=false -extension pdo_sqlite=false -apply
    if [ "$ID" = alpine ]; then
      test -n "$(find /etc/runlevels/default -name 'mpn-php-site-labphp-*')"
    else
      test -n "$(find /etc/systemd/system/multi-user.target.wants -name 'mpn-php-site-labphp-*')"
    fi
  fi
  fi
  wait_panel
  test "$(oom)" = "$before"
  snapshot installed
  # At 128 MiB, swapoff itself can OOM while faulting every swapped page
  # back into the still-running installer. Power off with transient swap
  # active instead; the next fresh kernel must boot with zero swap.
  if [ "$ram" = 128 ]; then
    if grep -Eq '^[[:space:]]*/root/mpn-vm-lab/install\.swap[[:space:]]' /etc/fstab; then
      echo 'installation swap must not be persistent' >&2; exit 1
    fi
    if [ "$swap_mode" = persistent ]; then
      # Separate, explicitly labeled 128 MiB test with real disk swap.
      printf '/root/mpn-vm-lab/install.swap none swap sw 0 0\n' >> /etc/fstab
      snapshot before_reboot_persistent_swap
    else
      snapshot before_reboot_transient_swap
    fi
  else
    swapoff -a
    rm -f /root/mpn-vm-lab/install.swap
    snapshot no_swap_after_install
  fi
  # The disposable Alpine image's external SSH daemon is independent of
  # Mini Panel's loopback SSH service. Keep the lab transport boot-enabled.
  if [ "$ID" = alpine ]; then
    rc-update add sshd default
    /usr/sbin/sshd -t
    rc-update show -v
    if command -v rc-depend >/dev/null; then rc-depend mpn-root mpn-web || true; fi
    rc-service sshd status || true
    rc-service mpn-ssh status
  fi
  echo INSTALL_PASS
  exit 0
fi
# The no-swap test remains strict; the separate swap test measures actual disk swap.
check_swap_mode() {
  total="$(awk '/^SwapTotal:/{print $2}' /proc/meminfo)"
  if [ "$swap_mode" = persistent ]; then
    test "$total" -ge 1040000
    grep -q '^/root/mpn-vm-lab/install.swap[[:space:]]' /proc/swaps
  else
    test "$total" = 0
  fi
}
check_swap_mode
if [ "$swap_mode" = none ]; then rm -f /root/mpn-vm-lab/install.swap; fi
before="$(oom)"
# A reboot must not hide killed processes before the HTTP test starts.
if [ "$before" != 0 ]; then echo "OOM during boot: $before" >&2; exit 1; fi
if [ "$ID" = debian ] && [ "$ram" = 128 ]; then
  systemctl is-active --quiet mpn-runtime-space.service
  df -Pk /run/systemd
  systemctl daemon-reload
  echo TINY_SYSTEMD_RELOAD_PASS
fi
if [ "$ID" = alpine ]; then
  # The panel must start by itself, without recovery/restarting the services.
  rc-service mpn-root status
  rc-service mpn-web status
fi
wait_panel
if [ "$ram" = 128 ] || [ "$ram" = 256 ]; then
  for path in /email /notify /dns/local /pagespeed /security/scan/run /services/mariadb/install; do
    test "$(curl --noproxy '*' -ksS -o /dev/null -w '%{http_code}' --max-time 5 "https://127.0.0.1:2610$path")" = 404
  done
  echo HIDDEN_ROUTES_PASS
fi
if [ "$ram" = 128 ]; then
  for key in php-8.4 sqlite mariadb; do
    if mpn services install -key "$key" -apply >/root/mpn-vm-lab/blocked.log 2>&1; then exit 1; fi
    grep -Fq 'service unavailable on this memory profile' /root/mpn-vm-lab/blocked.log
  done
  for bin in php84 php8.4 mariadbd; do
    if command -v "$bin" >/dev/null; then echo "unexpected tiny-tier binary: $bin" >&2; exit 1; fi
  done
fi
nginx -v 2>&1
probe() {
  if [ "$ram" = 128 ]; then
    test "$(curl --noproxy '*' -fsS --max-time 15 -H 'Host: labstatic.test' http://127.0.0.1/probe.txt)" = 42
  else
    test "$(curl --noproxy '*' -fsS --max-time 15 -H 'Host: labphp.test' http://127.0.0.1/probe.php)" = 42
  fi
}
for i in $(seq 1 30); do if probe; then break; fi; sleep 1; done
probe
if [ "$ram" = 512 ]; then
  # Reboot must restore both website configurations without a manual restart.
  for i in $(seq 1 15); do
    got="$(curl --noproxy '*' -fsS --max-time 5 -H 'Host: labphp.test' http://127.0.0.1/ext.php 2>/dev/null || true)"
    test "$got" = off && break
    sleep 1
  done
  test "$got" = off
  test "$(curl --noproxy '*' -fsS --max-time 5 -H 'Host: labpeer.test' http://127.0.0.1/ext.php)" = on
  snapshot isolated_profile_after_reboot
  echo "VM_512_EXTENSION_REBOOT_PASS os=$ID"
fi
sleep 10
snapshot idle
for i in $(seq 1 100); do probe; done
snapshot sequential_100
(for i in $(seq 1 50); do probe; done) &
p1=$!
(for i in $(seq 1 50); do probe; done) &
p2=$!
for i in $(seq 1 5); do snapshot "parallel_$i"; sleep 1; done
wait "$p1"
wait "$p2"
sleep 10
snapshot recovered
wait_panel
test "$(oom)" = "$before"
check_swap_mode
echo "VM_PROFILE_PASS ram=$ram swap=$swap_mode"
