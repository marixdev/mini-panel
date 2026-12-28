#!/bin/sh
# Only for the dedicated disposable Linode benchmark instance.
set -eu
test "$(id -u)" = 0
test "$(cat /etc/mpn-vps-lab)" = 115042217
grep -q '^ID=debian$' /etc/os-release
. /etc/os-release
test "$VERSION_ID" = 13
test ! -e /.dockerenv
test "$(uname -m)" = x86_64
cat /etc/os-release
uname -a
echo "VIRTUALIZATION: $(cat /sys/class/dmi/id/product_name 2>/dev/null || true)"
echo "CPUS: $(nproc)"
echo "BOOT: $(cat /proc/uptime)"
# Capture entire VM use; MemAvailable includes reclaimable cache.
snapshot() {
  stage="$1"
  awk -v stage="$stage" '{
    if ($1=="MemTotal:") t=$2
    if ($1=="MemAvailable:") a=$2
    if ($1=="SwapTotal:") st=$2
    if ($1=="SwapFree:") sf=$2
  } END {printf "MEMORY stage=%s total_mib=%.2f available_mib=%.2f used_mib=%.2f swap_used_mib=%.2f\n",stage,t/1024,a/1024,(t-a)/1024,(st-sf)/1024}' /proc/meminfo
  awk '/^oom_kill / {print "OOM_KILL_COUNT", $2}' /proc/vmstat
  for p in /proc/[0-9]*/smaps_rollup; do
    pid="${p%/smaps_rollup}"; pid="${pid##*/}"
    command="$(cat /proc/"$pid"/comm 2>/dev/null || true)"
    case "$command" in mpn|nginx|php-fpm8.4|php-fpm84|php-fpm|mariadbd|mysqld|sshd|sshd-session)
      awk -v c="$command" '/^Pss:/ {print c,$2}' "$p" 2>/dev/null || true;;
    esac
  done | awk -v stage="$stage" '{m[$1]+=$2} END {for(c in m) printf "SERVICE_PSS stage=%s mib=%.2f process=%s\n", stage, m[c]/1024,c}' | sort
}
snapshot bare_os
export DEBIAN_FRONTEND=noninteractive
# Protect test interfaces from the Internet without affecting admin SSH.
apt-get update -q
apt-get install -y --no-install-recommends nftables
nft -f - <<'NFT'
table inet mpn_lab {
 chain ingress {
  type filter hook input priority -20; policy accept;
  iifname != "lo" tcp dport {80,443,2610,2611,2612} drop
 }
}
NFT
nft list table inet mpn_lab
/root/mpn-lab/apply base /root/mpn-lab/mpn
systemctl start php8.4-fpm
sleep 15
snapshot default_base_services
/root/mpn-lab/apply panel /root/mpn-lab/mpn
sleep 15
snapshot default_panel_idle
mpn site add -name wp-bench-test -kind php -php 8.4 -host wp.bench.test -user wpbench
mpn site apply -name wp-bench-test -apply -ram 512
umask 077
if ! mpn app install -site wp-bench-test -app wordpress -title Benchmark -admin benchadmin -email benchmark@example.invalid -locale en_US -ram 512 -apply >/root/mpn-lab/wp-install.log 2>&1; then
 echo "WordPress installation failed; private installer log retained on VM"; exit 1
fi
wp() {
 runuser -u wpbench -- env --chdir=/home/wpbench/htdocs HOME=/home/wpbench php8.4 -d memory_limit=256M /usr/local/bin/wp-cli.phar --path=/home/wpbench/htdocs --no-color "$@"
}
wp core is-installed
post="$(wp post create --post_title=VPSBenchmark --post_content=VPSBenchmarkContent --post_status=publish --porcelain)"
case "$post" in ''|*[!0-9]*) exit 1;; esac
echo "VERSIONS:"
nginx -v; php8.4 -v | head -n 1; mariadb --version
probe() {
  body="$(mktemp)"
  if status="$(curl --noproxy '*' -fsS --max-time 20 --max-redirs 5 -L --resolve wp.bench.test:80:127.0.0.1 -o "$body" -w '%{http_code}' "http://wp.bench.test/?p=$post")"; then
    if grep -Fq VPSBenchmarkContent "$body"; then rm -f "$body"; return 0; fi
    printf 'WordPress probe: expected post content missing (HTTP %s)\n' "$status" >&2
  fi
  rm -f "$body"
  return 1
}
run_suite() {
 phase="$1"
 systemctl restart mariadb php8.4-fpm nginx
 for i in $(seq 1 15); do if probe; then break; fi; sleep 1; done
 probe
 sleep 20
 snapshot "${phase}_wordpress_idle"
 for i in $(seq 1 20); do probe; done
 snapshot "${phase}_wordpress_after_20"
 pids=""
 for worker in 1 2 3 4; do (for i in $(seq 1 10); do probe; done) & pids="$pids $!"; done
 for i in 1 2 3 4 5; do snapshot "${phase}_load_$i"; sleep 1; done
 for p in $pids; do wait "$p"; done
 sleep 15
 snapshot "${phase}_recovered_idle"
 start="$(date +%s)"
 pids=""
 for worker in 1 2 3 4; do (for i in $(seq 1 50); do probe; done) & pids="$pids $!"; done
 sample=0
 while :; do
   active=0
   for p in $pids; do if kill -0 "$p" 2>/dev/null; then active=1; fi; done
   sample=$((sample+1))
   snapshot "${phase}_extended_$sample"
   [ "$active" = 1 ] || break
   sleep 1
 done
 for p in $pids; do wait "$p"; done
 echo "BENCHMARK_PASS phase=$phase requests=260 workers=4 extended_seconds=$(($(date +%s)-start))"
 sleep 15
 snapshot "${phase}_extended_recovered"
}
run_suite default
# Lab-only: use identical small cache/pool policy as optimized Alpine.
# Not a production installer change.
cat >/etc/mysql/mariadb.conf.d/99-mpn.cnf <<'DB'
[mysqld]
bind-address=127.0.0.1
innodb_buffer_pool_size=32M
innodb_log_file_size=48M
max_connections=20
tmp_table_size=8M
max_heap_table_size=8M
performance_schema=OFF
aria_pagecache_buffer_size=16M
key_buffer_size=8M
table_open_cache=256
table_definition_cache=256
thread_cache_size=4
DB
sed -i 's/^opcache.memory_consumption=.*/opcache.memory_consumption=32/' /etc/php/8.4/fpm/conf.d/99-mpn.ini
sed -i 's/^pm.max_children = .*/pm.max_children = 2/' /etc/php/8.4/fpm/pool.d/wp-bench-test.conf
grep -Fx 'opcache.memory_consumption=32' /etc/php/8.4/fpm/conf.d/99-mpn.ini
grep -Fx 'pm.max_children = 2' /etc/php/8.4/fpm/pool.d/wp-bench-test.conf
for unit in mpn-root mpn-web mpn-notify; do
 install -d -m 0755 "/etc/systemd/system/$unit.service.d"
 printf '[Service]\nEnvironment=GOGC=50 GOMEMLIMIT=48MiB\n' >"/etc/systemd/system/$unit.service.d/90-lab-memory.conf"
done
systemctl daemon-reload
systemctl restart mpn-root mpn-web mpn-notify
systemctl restart mariadb
test "$(mariadb -N -e 'SELECT @@innodb_buffer_pool_size')" = 33554432
test "$(mariadb -N -e 'SELECT @@max_connections')" = 20
test "$(mariadb -N -e 'SELECT @@aria_pagecache_buffer_size')" = 16777216
for unit in mpn-root mpn-web mpn-notify; do
 systemctl is-active --quiet "$unit"
 systemctl show "$unit" -p Environment --value | grep -F 'GOMEMLIMIT=48MiB'
done
run_suite aligned
echo "PASS: real Debian 13 VM, default and matched low-memory configurations"
df -m /
