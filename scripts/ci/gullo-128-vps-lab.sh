#!/bin/sh
# Disposable 128 MiB OpenVZ host only. No MariaDB, swap or firewall modifications.
set -eu
test "$(id -u)" = 0
test "$(cat /root/mpn-gullo-lab/marker)" = gullo-openvz-128
grep -q '^ID=alpine$' /etc/os-release
test "$(uname -m)" = x86_64
awk '/^MemTotal:/ { print "GUEST_RAM_KIB", $2; if ($2 < 65536 || $2 > 131072) exit 1; ok=1 } END {if (!ok) exit 1}' /proc/meminfo
snapshot() {
  stage="$1"
  awk -v stage="$stage" '
    $1=="MemTotal:"{t=$2} $1=="MemAvailable:"{a=$2;has=1}
    $1=="MemFree:"{f=$2} $1=="Buffers:"{b=$2} $1=="Cached:"{c=$2}
    $1=="SwapTotal:"{st=$2} $1=="SwapFree:"{sf=$2}
    END {if(!has) a=f+b+c; printf "MEMORY stage=%s total_mib=%.2f available_mib=%.2f used_mib=%.2f swap_used_mib=%.2f source=%s\n",stage,t/1024,a/1024,(t-a)/1024,(st-sf)/1024,has?"MemAvailable":"estimate"}' /proc/meminfo
  for f in /sys/fs/cgroup/memory.events /sys/fs/cgroup/memory/memory.failcnt /sys/fs/cgroup/memory.current /sys/fs/cgroup/memory/memory.usage_in_bytes; do
    if [ -r "$f" ]; then printf 'CGROUP stage=%s field=%s ' "$stage" "${f##*/}"; tr '\n' ' ' <"$f"; echo; fi
  done
  if [ -r /proc/user_beancounters ]; then awk -v s="$stage" '$1=="privvmpages" || $1=="physpages" || $1=="oomguarpages" || $1=="kmemsize" {print "OPENVZ stage="s, $1,"failcnt="$NF}' /proc/user_beancounters; fi
  for p in /proc/[0-9]*/smaps_rollup; do
    pid="${p%/smaps_rollup}"; pid="${pid##*/}"
    c="$(cat "/proc/$pid/comm" 2>/dev/null || true)"
    case "$c" in mpn|nginx|php-fpm84|php-fpm|sshd|sshd-session)
      awk -v c="$c" '/^Pss:/ {print c,$2}' "$p" 2>/dev/null || true;; esac
  done | awk -v stage="$stage" '{m[$1]+=$2} END {for(c in m) printf "PSS stage=%s process=%s mib=%.2f\n",stage,c,m[c]/1024}' | sort
}
trap 'rc=$?; snapshot exit; echo "LAB_EXIT=$rc"; exit "$rc"' EXIT
snapshot bare_os
# Report IPv6 without leaking the globally delegated address into CI logs.
if ip -6 addr show scope global | grep -q 'inet6 '; then echo 'IPV6_GLOBAL_ADDRESS=present'; else echo 'IPV6_GLOBAL_ADDRESS=absent'; fi
if ip -6 route show default | grep -q default; then echo 'IPV6_DEFAULT_ROUTE=present'; else echo 'IPV6_DEFAULT_ROUTE=absent'; fi
/root/mpn-gullo-lab/apply base /root/mpn-gullo-lab/mpn
sleep 5
snapshot nginx_idle
/root/mpn-gullo-lab/apply panel /root/mpn-gullo-lab/mpn
rm -f /etc/nginx/http.d/default.conf
nginx -t
rc-service nginx reload
for svc in nginx mpn-root mpn-web mpn-ssh; do rc-service "$svc" status; done
for i in $(seq 1 20); do
  if curl -kfsS --max-time 4 https://127.0.0.1:2610/login -o /dev/null; then break; fi
  sleep 1
done
curl -kfsS --max-time 10 https://127.0.0.1:2610/login -o /dev/null
echo PANEL_LOGIN_PASS
sleep 10
snapshot panel_idle
if ! command -v sqlite3 >/dev/null; then mpn services install -key sqlite -apply; fi
mpn services install -key php-8.4 -apply
sqlite3 /root/mpn-gullo-lab/probe.db 'create table if not exists t (n integer); delete from t; insert into t values (42);'
test "$(sqlite3 /root/mpn-gullo-lab/probe.db 'select n from t;')" = 42
php84 -r 'if(!class_exists("SQLite3") || !in_array("sqlite", PDO::getAvailableDrivers())) exit(1);'
echo SQLITE_CLI_PHP_PASS
if [ -f /opt/mpn/ioncube/8.4/ioncube_loader.so ]; then
  php84 -r 'exit(function_exists("ioncube_loader_version") ? 1 : 0);'
  php84 -n -d zend_extension=/opt/mpn/ioncube/8.4/ioncube_loader.so -r 'exit(function_exists("ioncube_loader_version") ? 0 : 1);'
  echo IONCUBE_STAGED_DISABLED_PASS
else
  echo IONCUBE_STAGE_UNAVAILABLE
fi
mpn site add -name gullo-probe -kind php -php 8.4 -host gullo-probe.test -user gulloprobe
mpn site apply -name gullo-probe -apply -ram 128
# Test config only: add IPv6 loopback without exposing the panel or live site.
sed -i '/listen 127\.0\.0\.1:80;/a\    listen [::1]:80;' /etc/nginx/http.d/mpn-site-gullo-probe.conf
nginx -t
rc-service nginx reload
cp /root/mpn-gullo-lab/probe.db /home/gulloprobe/probe.db
chown gulloprobe /home/gulloprobe/probe.db
chmod 0600 /home/gulloprobe/probe.db
printf '%s\n' '<?php $db = new SQLite3("/home/gulloprobe/probe.db", SQLITE3_OPEN_READONLY); echo PHP_MAJOR_VERSION.".".PHP_MINOR_VERSION." ".$db->querySingle("select n from t");' > /home/gulloprobe/htdocs/probe.php
chown gulloprobe /home/gulloprobe/htdocs/probe.php
chmod 0644 /home/gulloprobe/htdocs/probe.php
probe() {
  test "$(curl --noproxy '*' -fsS --max-time 15 -H 'Host: gullo-probe.test' "$1")" = '8.4 42'
}
for i in $(seq 1 20); do if probe http://127.0.0.1/probe.php; then break; fi; sleep 1; done
probe http://127.0.0.1/probe.php
echo PHP_SQLITE_IPV4_PASS
if probe 'http://[::1]/probe.php'; then echo PHP_SQLITE_IPV6_LOOPBACK_PASS; else echo PHP_SQLITE_IPV6_LOOPBACK_FAIL; fi
if curl --noproxy '*' -6 -fsS --max-time 12 https://dl-cdn.alpinelinux.org/alpine/ -o /dev/null; then echo IPV6_OUTBOUND_HTTPS_PASS; else echo IPV6_OUTBOUND_HTTPS_UNAVAILABLE; fi
sleep 10
snapshot php_sqlite_idle
for i in $(seq 1 20); do probe http://127.0.0.1/probe.php; done
snapshot sequential_20
(for i in $(seq 1 20); do probe http://127.0.0.1/probe.php; done) & p1=$!
(for i in $(seq 1 20); do probe http://127.0.0.1/probe.php; done) & p2=$!
for i in 1 2 3 4 5; do snapshot "load_$i"; sleep 1; done
wait "$p1"; wait "$p2"
sleep 10
snapshot recovered_idle
df -m /
echo PHP_SQLITE_60_REQUESTS_PASS
