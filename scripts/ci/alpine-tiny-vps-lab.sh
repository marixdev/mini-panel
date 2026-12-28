#!/bin/sh
# Only for the dedicated disposable Linode benchmark instance.
set -eu
test "$(id -u)" = 0
test "$(cat /etc/mpn-vps-lab)" = 115042217
grep -q '^ID=alpine$' /etc/os-release
test ! -e /.dockerenv
test "$(uname -m)" = x86_64
mode="${1:-}"
case "$mode" in install|reboot) ;; *) exit 1;; esac
awk -v mode="$mode" '/^MemTotal:/ {print "GUEST_RAM_KIB", $2; if (mode=="install" && ($2>262144 || $2<=131072)) exit 1; if (mode=="reboot" && ($2>131072 || $2<32768)) exit 1}' /proc/meminfo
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
    case "$command" in mpn|nginx|php-fpm84|php-fpm|mariadbd|mysqld|sshd|sshd-session)
      awk -v c="$command" '/^Pss:/ {print c,$2}' "$p" 2>/dev/null || true;;
    esac
  done | awk -v stage="$stage" '{m[$1]+=$2} END {for(c in m) printf "SERVICE_PSS stage=%s mib=%.2f process=%s\n", stage, m[c]/1024,c}' | sort
}
if [ "$mode" = install ]; then
snapshot bare_os
/root/mpn-lab/apply base /root/mpn-lab/mpn
# Disable stock PHP pool to measure actual managed site pools only. Nginx lab
# vhosts created below are loopback-only; remove the stock public default.
rm -f /etc/nginx/http.d/default.conf
# Keep the default PHP pool until the managed WordPress pool exists.
sleep 15
snapshot base_services
mariadb -N -e "SELECT @@innodb_buffer_pool_size, @@max_connections, @@aria_pagecache_buffer_size" | awk '{print "DB_LIMITS pool_bytes=" $1 " max_connections=" $2 " aria_bytes=" $3; if ($1>33554432 || $2!=20 || $3>16777216) exit 1}'
/root/mpn-lab/apply panel /root/mpn-lab/mpn
sleep 15
snapshot panel_idle
# Check effective runtime environment without exposing unrelated process variables.
go_tuned=0
for p in /proc/[0-9]*/comm; do
  [ "$(cat "$p" 2>/dev/null || true)" = mpn ] || continue
  envfile="${p%/comm}/environ"
  if tr "\\000" "\\n" <"$envfile" | grep -Fxq GOMEMLIMIT=48MiB && tr "\\000" "\\n" <"$envfile" | grep -Fxq GOGC=50; then go_tuned=$((go_tuned+1)); fi
done
echo "GO_TUNED processes=$go_tuned"
test "$go_tuned" -ge 2
mpn site add -name wp-bench-test -kind php -php 8.4 -host wp.bench.test -user wpbench
mpn site apply -name wp-bench-test -apply -ram 512
rm -f /etc/php84/php-fpm.d/www.conf
rc-service php-fpm84 restart
# Credentials printed by the installer stay on the lab host, never in logs.
umask 077
if ! mpn app install -site wp-bench-test -app wordpress -title Benchmark -admin benchadmin -email benchmark@example.invalid -locale en_US -ram 512 -apply >/root/mpn-lab/wp-install.log 2>&1; then
  echo "WordPress installation failed; private installer log retained on VM"
  exit 1
fi
wp() {
  runuser -u wpbench -- env --chdir=/home/wpbench/htdocs HOME=/home/wpbench php84 -d memory_limit=256M /usr/local/bin/wp-cli.phar --path=/home/wpbench/htdocs --no-color "$@"
}
grep -Eq "^pm.max_children = 2$" /etc/php84/php-fpm.d/mpn-site-wp-bench-test.conf
grep -Eq "^opcache.memory_consumption=32$" /etc/php84/conf.d/99-mpn-opcache.ini
echo "PHP_LIMITS max_children=2 opcache_mib=32"
wp core is-installed
post="$(wp post create --post_title=VPSBenchmark --post_content=VPSBenchmarkContent --post_status=publish --porcelain)"
case "$post" in ''|*[!0-9]*) exit 1;; esac
# Restore and restart service configuration before measuring steady state.
rc-service mariadb restart
rc-service php-fpm84 restart
rc-service nginx restart
printf '%s\n' "$post" > /root/mpn-lab/post-id
else
sleep 30
snapshot reboot_idle
for svc in mariadb php-fpm84 nginx mpn-root mpn-web mpn-ssh; do rc-service "$svc" status; done
post="$(cat /root/mpn-lab/post-id)"
fi
probe() {
  body="$(mktemp)"
  if status="$(curl --noproxy '*' -fsS --max-time 20 --max-redirs 5 -L --resolve wp.bench.test:80:127.0.0.1 -o "$body" -w '%{http_code}' "http://wp.bench.test/?p=$post")"; then
    if grep -Fq VPSBenchmarkContent "$body"; then rm -f "$body"; return 0; fi
    printf 'WordPress probe: expected post content missing (HTTP %s)\n' "$status" >&2
  fi
  rm -f "$body"
  return 1
}
for i in $(seq 1 15); do if probe; then break; fi; sleep 1; done
probe
panel_status="$(curl --noproxy '*' -ksS --max-time 30 -o /dev/null -w '%{http_code}' https://127.0.0.1:2610/setup)"
echo "PANEL_SETUP_HTTP $panel_status (403 expected for uninitialized panel without setup key)"
test "$panel_status" = 403
sleep 20
snapshot wordpress_idle
for i in $(seq 1 20); do probe; done
snapshot wordpress_after_20
# 4 concurrent workers, each doing 10 requests, while sampling VM memory.
pids=""
for worker in 1 2 3 4; do
  (for i in $(seq 1 10); do probe; done) &
  pids="$pids $!"
done
for i in 1 2 3 4 5; do snapshot "load_$i"; sleep 1; done
for p in $pids; do wait "$p"; done
sleep 15
snapshot recovered_idle
echo "PASS: actual Linode VM, live WordPress content, 20 sequential and 40 requests in four workers"
# Extended four-worker run; keep the original measurements comparable.
start="$(date +%s)"
pids=""
for worker in 1 2 3 4; do
  (for i in $(seq 1 50); do probe; done) &
  pids="$pids $!"
done
sample=0
while :; do
  active=0
  for p in $pids; do if kill -0 "$p" 2>/dev/null; then active=1; fi; done
  sample=$((sample+1))
  snapshot "extended_$sample"
  [ "$active" = 1 ] || break
  sleep 1
done
for p in $pids; do wait "$p"; done
echo "EXTENDED_PASS requests=200 workers=4 seconds=$(($(date +%s)-start))"
sleep 15
snapshot extended_recovered
echo "FILESYSTEM:"
df -m /

 test "$(awk '/^oom_kill / {print $2}' /proc/vmstat)" = 0
 echo "PASS mode=$mode"
