#!/usr/bin/env bash
set -euo pipefail
ram=1024
TEST_PHP="${TEST_PHP:-8.4}"
TEST_BACKEND="${TEST_BACKEND:-nginx}"
[ "$TEST_APP" != wordpress ] || ram=512
docker run --rm --init -i --memory="${ram}m" --memory-swap="${ram}m" --cpus=1 -e TEST_APP -e TEST_PHP -e TEST_BACKEND \
  --cap-add SYS_ADMIN --cap-add NET_ADMIN --security-opt seccomp=unconfined --security-opt apparmor=unconfined \
  -v "$RUNNER_TEMP/panel-lab:/opt/test:ro" alpine:3.25 sh -es <<'ALPINE'
set -eu
apk add --no-cache openrc curl socat jq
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
trap 'cat /var/log/nginx/error.log /var/log/mpn/sites/lab/error.log 2>/dev/null || true' EXIT
/opt/test/mpn alpine-preview -php "$TEST_PHP" -engine mariadb -apply
mpn site add -name lab -user lab -kind php -php "$TEST_PHP" -host lab.example.test -php-backend "$TEST_BACKEND"
mpn site apply -name lab -apply
umask 077
rpc() { printf '%s\n' "$1" | su -s /bin/sh -c 'socat -t 900 - UNIX-CONNECT:/run/mpn/root.sock' mpn-web; }
req="$(jq -nc --arg app "$TEST_APP" '{op:"app.install",site:"lab",app:$app,app_title:"Lab",app_admin:"labadmin",app_email:"lab@example.test",app_locale:"en_US"}')"
rpc "$req" >/tmp/app.log
if ! jq -e '.ok' /tmp/app.log >/dev/null; then
  jq -r '.output // .error // "unknown error"' /tmp/app.log | sed -E '/password:|DB_PASSWORD|DBPass/d' >&2
  exit 1
fi
echo "Installed $TEST_APP"
nginx -t
case "$TEST_APP" in
  laravel|codeigniter) sub=public;;
  cakephp) sub=webroot;;
  yii) sub=web;;
  *) sub=;;
esac
root=/home/lab/htdocs
[ -z "$sub" ] || root="$root/$sub"
test -f "$root/index.php"
if [ "$TEST_BACKEND" = apache ]; then
  rc-service mpn-apache-lab status
  grep -Fq "DocumentRoot \"$root\"" /etc/mpn-apache/lab.conf
  test "$(stat -c '%u:%G:%a' /run/mpn-apache-front/lab.sock)" = "0:nginx:660"
fi
grep -Fq "root $root;" /etc/nginx/http.d/mpn-site-lab.conf
test "$(stat -c %U "$root/index.php")" = lab
url=http://lab.example.test
probe() { curl --noproxy '*' --resolve lab.example.test:80:127.0.0.1 -sS --max-time 25 "$@"; }
if [ "$TEST_APP" = wordpress ]; then
  rpc '{"op":"wp.status","site":"lab"}' | jq -e '.ok and (.output|fromjson|.version != "")'
  rpc '{"op":"wp.search","site":"lab","wp_kind":"plugin","wp_term":"classic editor"}' >/tmp/wp-search
  jq -e '.ok' /tmp/wp-search
  for action in install activate deactivate delete; do
    req="$(jq -nc --arg action "$action" '{op:"wp.run",site:"lab",wp_kind:"plugin",wp_action:$action,wp_slug:"classic-editor"}')"
    rpc "$req" | jq -e '.ok'
  done
  test "$(probe -o /dev/null -w '%{http_code}' "$url/wp-config.php")" = 403
fi
if [ "$TEST_APP" = phpbb ]; then
  test -f "$root/install/app.php"
  rc-service mpn-phpbb-check status
  for i in $(seq 1 20); do
    code="$(probe -L -o /tmp/body -w '%{http_code}' "$url/install/" || true)"
    [ "$code" = 200 ] && grep -qi phpbb /tmp/body && break
    sleep 1
  done
  echo "phpBB installer HTTP status: $code"
  test "$code" = 200
  if ! grep -qi phpbb /tmp/body; then
    echo "Unexpected installer response: $(wc -c < /tmp/body) bytes"
    head -c 1200 /tmp/body >&2
    exit 1
  fi
  denied="$(probe -o /dev/null -w '%{http_code}' "$url/config.php")"
  echo "phpBB config HTTP status: $denied"
  test "$denied" = 403
  # Exercise the Panel's post-install closeout using an isolated fixture.
  # The browser-driven phpBB setup is not automated by this fixture.
  mariadb -e 'CREATE TABLE lab.phpbb_users (user_type int); INSERT INTO lab.phpbb_users VALUES (3);'
  runuser -u lab -- sh -c 'cat > /home/lab/htdocs/config.php' <<'PHPBB'
<?php
$dbname = 'lab';
$table_prefix = 'phpbb_';
define('PHPBB_INSTALLED', true);
PHPBB
  runuser -u lab -- rm -f "$root/store/install_config.php"
  mpn app phpbb-check -apply
  if [ -e "$root/install" ]; then ls -ld "$root/install"; exit 1; fi
  grep -Fq 'location ^~ /install/ { return 404; }' /etc/nginx/http.d/mpn-site-lab.conf
  for i in $(seq 1 15); do
    code="$(probe -o /dev/null -w '%{http_code}' "$url/install/" || true)"
    [ "$code" = 404 ] && break
    sleep 1
  done
  echo "phpBB closed installer HTTP status: $code"
  test "$code" = 404
  test "$(probe -o /dev/null -w '%{http_code}' "$url/config.php")" = 403
else
  for i in $(seq 1 20); do
    code="$(probe -L -o /tmp/body -w '%{http_code}' "$url/" || true)"
    [ "$code" = 200 ] && break
    sleep 1
  done
  test "$code" = 200
  test -s /tmp/body
fi
if [ -n "$sub" ]; then
  # Never serve project configuration or vendor files from the nonpublic root.
  code="$(probe -o /tmp/secret -w '%{http_code}' "$url/.env")"
  test "$code" = 403
  ! grep -q DB_PASSWORD /tmp/secret
fi
case "$TEST_PHP" in 8.[345]) service=php-fpm${TEST_PHP%.*}${TEST_PHP#*.};; *) service=mpn-php${TEST_PHP%.*}${TEST_PHP#*.}-fpm;; esac
rc-service "$service" restart
rc-service nginx restart
mpn site apply -name lab -apply
nginx -t
echo "PASS: $TEST_APP installation, document root, HTTP and reapply"
ALPINE
