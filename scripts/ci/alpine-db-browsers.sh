#!/usr/bin/env bash
set -euo pipefail
docker run --rm --init -i --cap-add NET_ADMIN --memory=512m --memory-swap=512m --cpus=1 \
  -v "$RUNNER_TEMP/panel-lab:/opt/test:ro" alpine:3.25 sh -es <<'ALPINE'
set -eu
apk add --no-cache openrc nginx nginx-openrc curl jq socat mariadb mariadb-openrc mariadb-client php84 php84-fpm php84-opcache nftables iproute2
printf '\nrc_sys="docker"\n' >> /etc/rc.conf
mkdir -p /run/openrc
printf 'default\n' > /run/openrc/softlevel
cat >/etc/init.d/container-net <<'SERVICE'
#!/sbin/openrc-run
depend() { provide net; }
start() { ip route >/dev/null; }
SERVICE
chmod +x /etc/init.d/container-net
rc-update add container-net default
rc-service container-net start
MPN_ALPINE_LAB=1 /opt/test/installer.test -test.run '^TestAlpineLabApply$' -test.v -test.timeout=10m
MPN_ALPINE_LAB=1 /opt/test/installer.test -test.run '^TestAlpineLabPanelApply$' -test.v -test.timeout=10m
sed -i 's/listen 127.0.0.1:2610 ssl;/listen 0.0.0.0:2610 ssl;\n    listen [::]:2610 ssl;/' /etc/nginx/http.d/01-mpn-panel-lab.conf
nginx -t
rc-service nginx restart
mpn firewall enable -apply
hostip="$(hostname -i | awk '{print $1}')"
trap 'cat /var/log/mpn-web.log /var/log/mpn-root.log /var/log/nginx/error.log 2>/dev/null || true' EXIT
(umask 077; mpn services install -key postgresql -series 18 -apply)
mpn site add -name browser -user browser -kind static -host browser.example.test
mpn site apply -name browser -apply
# Check the exact site overview measurement using Alpine's native BusyBox du.
# A sparse file verifies apparent bytes, not allocated filesystem blocks.
before="$(mpn site info -name browser | jq -er 'select(.disk_cut != true) | .disk_bytes')"
dd if=/dev/zero of=/home/browser/overview-size-fixture bs=1 count=1 seek=1048575
mpn site info -name browser | jq -e --argjson before "$before" '(.disk_cut != true) and (.disk_bytes >= ($before + 1048576))'
rm /home/browser/overview-size-fixture
echo 'PASS: Alpine site overview disk usage in apparent bytes'
mpn db add -site browser -name browser_pg -engine postgresql -apply >/tmp/pg-fixture
mpn db add -site browser -name browser_db -engine mysql -apply >/tmp/my-fixture
mpn services install -key adminer -apply
sleep 6
mpn services install -key phpmyadmin -apply
sleep 6
php83 -l /usr/share/mpn/phpmyadmin/signon.php
php83 -l /usr/share/mpn/adminer/adminer-plugins.php
base="https://$hostip:2610"
mpn firewall status -json | jq -e '(.locked.panel | sort) == [2610,2611,2613]'
for i in $(seq 1 20); do
  if curl -kfsS --max-time 2 "$base/login" >/dev/null; then break; fi
  sleep 1
done
rc-service mpn-web status
rc-service mpn-db-browser-clean status
for port in 2611 2613; do
  test "$(curl -ksS -o /dev/null -w '%{http_code}' "https://$hostip:$port/")" = 302
  test "$(curl -gksS -o /dev/null -w '%{http_code}' "https://[::1]:$port/")" = 302
done
test "$(curl -ksS -o /dev/null -w '%{http_code}' "$base/_adminer/ticket?t=bad")" = 404
test "$(curl -ksS -o /dev/null -w '%{http_code}' "$base/_pma/ticket?t=bad")" = 404
pw="$(head -c 24 /dev/urandom | od -An -tx1 | tr -d ' \n')"
printf '%s\n' "$pw" | mpn web passwd -stdin
# Password changes restart the web listener. Wait for its new socket before login.
ready=0
for i in $(seq 1 30); do
  if curl -kfsS --max-time 2 "$base/login" >/dev/null; then ready=1; break; fi
  sleep 1
done
test "$ready" = 1
test "$(curl -ksS -o /dev/null -w '%{http_code}' -c /tmp/cookies -H "Origin: $base" --data-urlencode user=admin --data-urlencode "password=$pw" "$base/login")" = 303
csrf="$(curl -kfsS -b /tmp/cookies "$base/sites/browser/databases" | sed -n 's/.*name="csrf" value="\([^"]*\)".*/\1/p' | head -n 1)"
test -n "$csrf"
# SQLite must not be creatable before the optional service is installed.
if ! test -x /usr/bin/sqlite3; then
  curl -kfsS -b /tmp/cookies "$base/sites/browser/databases" >/tmp/sqlite-off
  if grep -Fq 'value="sqlite"' /tmp/sqlite-off; then exit 1; fi
  if mpn sqlite create -site browser -id absent -apply; then exit 1; fi
fi
if ! test -x /usr/bin/sqlite3; then mpn services install -key sqlite -apply; fi
mpn sqlite create -site browser -id managed -apply
sqlite_path=/home/browser/.mpn-sqlite/managed.sqlite3
sqlite3 "$sqlite_path" "CREATE TABLE items(value TEXT); INSERT INTO items VALUES('before');"
curl -kfsS -b /tmp/cookies "$base/sites/browser/databases" >/tmp/sqlite-list
grep -Fq 'data-copy="/home/browser/.mpn-sqlite/managed.sqlite3"' /tmp/sqlite-list
grep -Fq '/databases/sqlite/remove?site=browser' /tmp/sqlite-list
curl -kfsS -b /tmp/cookies "$base/databases/sqlite?site=browser&name=managed&table=items" >/tmp/sqlite-manage
grep -Fq '/databases/sqlite/edit?' /tmp/sqlite-manage
curl -kfsS -b /tmp/cookies "$base/databases/sqlite/edit?site=browser&name=managed&table=items&row=1&column=value" >/tmp/sqlite-edit
token="$(sed -n 's/.*name="token" value="\([^"]*\)".*/\1/p' /tmp/sqlite-edit | head -n 1)"
test -n "$token"
test "$(curl -ksS -o /dev/null -w '%{http_code}' -b /tmp/cookies -H "Origin: $base" --data-urlencode "csrf=$csrf" --data-urlencode site=browser --data-urlencode name=managed --data-urlencode table=items --data-urlencode row=1 --data-urlencode column=value --data-urlencode kind=text --data-urlencode value=after --data-urlencode "token=$token" "$base/databases/sqlite/edit")" = 303
test "$(sqlite3 "$sqlite_path" 'SELECT value FROM items')" = after
curl -kfsS -b /tmp/cookies "$base/databases/sqlite/remove?site=browser&name=managed" >/tmp/sqlite-remove
grep -Fq 'name="confirm"' /tmp/sqlite-remove
test "$(curl -ksS -o /dev/null -w '%{http_code}' -b /tmp/cookies -H "Origin: $base" --data-urlencode "csrf=$csrf" --data-urlencode site=browser --data-urlencode name=managed --data-urlencode confirm=managed "$base/databases/sqlite/remove")" = 303
test ! -e "$sqlite_path"
echo 'PASS: installed-only SQLite list, management cell edit, confirmed database removal'
curl -kfsS -b /tmp/cookies -H "Origin: $base" --data-urlencode "csrf=$csrf" --data-urlencode name=browser_pg "$base/databases/adminer" >/tmp/adminer-link
link="$(grep -Eo 'https://[0-9.]+:2613/\?mpn_ticket=[A-Za-z0-9_-]+' /tmp/adminer-link | head -n 1)"
test -n "$link"
curl -kfsSL -b /tmp/cookies -c /tmp/cookies "$link" >/tmp/adminer-page
grep -Fq browser_pg /tmp/adminer-page
# A one-use link must keep status 403 but render the responsive branded HTML notice.
test "$(curl -ksS -b /tmp/cookies -H 'Accept-Language: vi' -D /tmp/notice-headers -o /tmp/notice-body -w '%{http_code}' "$link")" = 403
grep -iq '^Content-Type: text/html' /tmp/notice-headers
grep -Fq 'name="viewport"' /tmp/notice-body
grep -Fq 'Mini Panel' /tmp/notice-body
grep -Fq 'Liên kết này đã được dùng hoặc đã hết hạn' /tmp/notice-body
grep -Fq 'Về bảng điều khiển' /tmp/notice-body
grep -Fq 'HTTP 403' /tmp/notice-body
curl -kfsS -b /tmp/cookies -H "Origin: $base" --data-urlencode "csrf=$csrf" --data-urlencode name=browser_db "$base/databases/pma" >/tmp/pma-link
link="$(grep -Eo 'https://[0-9.]+:2611/signon[.]php\?t=[A-Za-z0-9_-]+' /tmp/pma-link | head -n 1)"
test -n "$link"
curl -kfsSL -b /tmp/cookies -c /tmp/cookies "$link" >/tmp/pma-page
grep -Fq browser_db /tmp/pma-page
# A one-use link must keep status 403 but render the responsive branded HTML notice.
test "$(curl -ksS -b /tmp/cookies -H 'Accept-Language: vi' -D /tmp/notice-headers -o /tmp/notice-body -w '%{http_code}' "$link")" = 403
grep -iq '^Content-Type: text/html' /tmp/notice-headers
grep -Fq 'name="viewport"' /tmp/notice-body
grep -Fq 'Mini Panel' /tmp/notice-body
grep -Fq 'Liên kết này đã được dùng hoặc đã hết hạn' /tmp/notice-body
grep -Fq 'Về bảng điều khiển' /tmp/notice-body
grep -Fq 'HTTP 403' /tmp/notice-body
echo 'PASS: responsive expired-ticket notices for Adminer and phpMyAdmin'
# Verify upgrades repair installed notice assets without reinstalling either browser.
printf '\n<!-- outdated notice -->\n' >> /usr/share/mpn/phpmyadmin/signon.php
printf '\n// outdated notice\n' >> /usr/share/mpn/adminer/adminer-plugins.php
mpn panel sync -apply
! grep -Fq 'outdated notice' /usr/share/mpn/phpmyadmin/signon.php
! grep -Fq 'outdated notice' /usr/share/mpn/adminer/adminer-plugins.php
php83 -l /usr/share/mpn/phpmyadmin/signon.php
php83 -l /usr/share/mpn/adminer/adminer-plugins.php
mpn db pmaclean -all -apply
mpn db adminerclean -all -apply
echo 'PASS: authenticated database browser links and ticket exchange'
ALPINE
