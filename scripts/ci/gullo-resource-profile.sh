#!/bin/sh
# Existing disposable Alpine OpenVZ 128 MiB host only. Roll back the binary after the smoke test.
set -eu
d=/root/mpn-profile-smoke
test "$(id -u)" = 0
test "$(hostname)" = x.mpanel.biz
test "$(cat /root/mpn-gullo-lab/marker)" = gullo-openvz-128
grep -q '^ID=alpine$' /etc/os-release
awk '/^MemTotal:/ {if ($2<65536 || $2>131072) exit 1; ok=1} END {if (!ok) exit 1}' /proc/meminfo
test ! -e /home/mpn128probe
! id mpn128probe >/dev/null 2>&1
snapshot() {
  awk -v stage="$1" '/^MemTotal:/ {t=$2} /^MemAvailable:/ {a=$2} /^SwapTotal:/ {s=$2} /^SwapFree:/ {f=$2} END {printf "MEMORY stage=%s total_mib=%.2f available_mib=%.2f swap_used_mib=%.2f\n",stage,t/1024,a/1024,(s-f)/1024}' /proc/meminfo
}
cp -p /usr/local/bin/mpn "$d/previous"
created=0
cleanup() {
  rc=$?
  trap - EXIT
  if [ "$created" = 1 ]; then /usr/local/bin/mpn site remove -name mpn128probe -purge -apply || rc=1; fi
  rc-service mpn-web stop || true
  rc-service mpn-root stop || true
  mv "$d/previous" /usr/local/bin/mpn
  rc-service mpn-root start || rc=1
  rc-service mpn-web start || rc=1
  snapshot rollback
  rm -rf "$d"
  echo "LAB_EXIT=$rc"
  exit "$rc"
}
trap cleanup EXIT
snapshot before
rc-service mpn-web stop
rc-service mpn-root stop
install -m 755 "$d/mpn" /usr/local/bin/mpn.new
mv /usr/local/bin/mpn.new /usr/local/bin/mpn
rc-service mpn-root start
rc-service mpn-web start
for i in $(seq 1 20); do if curl -kfsS --max-time 5 https://127.0.0.1:2610/login -o /dev/null; then break; fi; sleep 1; done
curl -kfsS --max-time 10 https://127.0.0.1:2610/login -o /dev/null
snapshot panel
for path in /email /notify /security/scan/run /services/php-8.4/install /services/sqlite/install /sites/demo/databases /dns/local /pagespeed; do
  test "$(curl -ksS -o /dev/null -w '%{http_code}' --max-time 8 "https://127.0.0.1:2610$path")" = 404
done
echo HIDDEN_ROUTES_PASS
for key in php-8.4 sqlite; do
  if /usr/local/bin/mpn services install -key "$key" -apply >"$d/blocked" 2>&1; then echo ERROR_INSTALL_ALLOWED; exit 1; fi
  grep -q 'service unavailable on this memory profile' "$d/blocked"
done
echo BLOCKED_INSTALL_PASS
/usr/local/bin/mpn site add -name mpn128probe -kind static -host mpn128probe.test -user mpn128probe
created=1
/usr/local/bin/mpn site apply -name mpn128probe -apply
printf '%s\n' 'mpn-tiny-static-ok' >/home/mpn128probe/htdocs/profile.txt
chmod 0644 /home/mpn128probe/htdocs/profile.txt
for i in $(seq 1 25); do
  test "$(curl --noproxy '*' -fsS --max-time 5 -H 'Host: mpn128probe.test' http://127.0.0.1/profile.txt)" = mpn-tiny-static-ok
done
snapshot static_25
echo STATIC_25_REQUESTS_PASS
