#!/usr/bin/env bash
set -euo pipefail
docker run --rm --init -i -e MPN_TEST_MACHINE --memory=512m --memory-swap=512m --cpus=1 \
  -v "$RUNNER_TEMP/panel-lab:/opt/test:ro" \
  alpine:3.25 sh -es <<'ALPINE' 2>&1 | tee "$RUNNER_TEMP/panel-lab/report.log"
set -eu
test "$(uname -m)" = "${MPN_TEST_MACHINE:?}"
apk add --no-cache openrc nginx nginx-openrc socat curl php84 php84-fpm php84-opcache mariadb mariadb-openrc mariadb-client jq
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
test "$(mariadb -N -e 'SELECT @@innodb_buffer_pool_size')" -le 33554432
test "$(mariadb -N -e 'SELECT @@max_connections')" = 20
test "$(mariadb -N -e 'SELECT @@bind_address')" = 127.0.0.1
trap 'cat /var/log/mpn-root.log /var/log/mpn-web.log /var/log/mpn-ssh.log 2>/dev/null || true' EXIT
/opt/test/mpn alpine-plan -php none -engine none -panel
MPN_ALPINE_LAB=1 /opt/test/installer.test -test.run '^TestAlpineLabPanelApply$' -test.v -test.timeout=10m
for service in mpn-root mpn-web nginx mpn-ssh; do
  rc-service "$service" status
  test -L "/etc/runlevels/default/$service"
done
base=https://127.0.0.1:2610
wait_web() {
  for i in $(seq 1 30); do
    if curl -kfsS --max-time 2 "$base/login" -o /tmp/login.html; then return 0; fi
    sleep 1
  done
  return 1
}
wait_web
test "$(stat -c '%U:%G:%a' /run/mpn-web)" = root:root:755
test "$(stat -c '%U:%G:%a' /run/mpn-web/web.sock)" = root:mpn-front:660
test "$(stat -c '%U:%G:%a' /run/mpn/root.sock)" = root:mpn-web:660
webuid="$(id -u mpn-web)"
found=0
for status in /proc/[0-9]*/status; do
  if awk -v u="$webuid" '$1=="Uid:" && $2==u && $3==u && $4==u && $5==u {found=1} END {exit !found}' "$status" 2>/dev/null; then
    grep -Eq '^NoNewPrivs:[[:space:]]+1$' "$status"
    grep -Eq '^CapEff:[[:space:]]+0+$' "$status"
    found=1
  fi
done
test "$found" = 1
adduser -D -H -s /bin/sh outsider
if su -s /bin/sh -c 'curl --max-time 2 --unix-socket /run/mpn-web/web.sock http://localhost/login' outsider; then exit 1; fi
if su -s /bin/sh -c 'echo "{}" | socat -t 2 - UNIX-CONNECT:/run/mpn/root.sock' outsider; then exit 1; fi
if su -s /bin/sh -c 'curl --max-time 2 --unix-socket /run/mpn-web/web.sock http://localhost/login' mpn-web; then exit 1; fi
rpc() {
  printf '%s\n' "$1" | su -s /bin/sh -c 'socat -t 120 - UNIX-CONNECT:/run/mpn/root.sock' mpn-web
}
rpc '{"op":"services.status"}' | tee /tmp/rpc-status | grep -q '"ok":true'
rpc '{"op":"panel.uninstall"}' | grep -q 'operation not supported'
pw="$(head -c 24 /dev/urandom | od -An -tx1 | tr -d ' \n')"
printf '%s\n' "$pw" | /usr/local/bin/mpn web passwd -stdin
wait_web
test "$(curl -ksS -o /dev/null -w '%{http_code}' "$base/dashboard")" = 303
test "$(curl -ksS -o /dev/null -w '%{http_code}' -c /tmp/cookies -H "Origin: $base" --data-urlencode user=admin --data-urlencode "password=$pw" "$base/login")" = 303
grep -q 'mpn' /tmp/cookies
# Exercise the authenticated browser handler, not just a hand-written vhost.
csrf="$(curl -kfsS -b /tmp/cookies "$base/sites/new?kind=static" | sed -n 's/.*name="csrf" value="\([^"]*\)".*/\1/p' | head -n 1)"
test -n "$csrf"
curl -ksS -b /tmp/cookies -H "Origin: $base" --data-urlencode "csrf=$csrf" --data-urlencode kind=static --data-urlencode hosts=static.example.test --data-urlencode user=labstatic "$base/sites/add" -o /tmp/static-result
test -f /etc/nginx/http.d/mpn-site-static-example-test.conf || { cat /tmp/static-result; exit 1; }
# OpenRC reload returns before old nginx workers have drained.
# Retry a real HTTP assertion, not merely nginx -t or file existence.
probe() {
  host="$1"; path="$2"; pattern="$3"
  for i in $(seq 1 15); do
    if curl -fsS --max-time 2 -H "Host: $host" "http://127.0.0.1$path" -o /tmp/site-probe && grep -Eq "$pattern" /tmp/site-probe; then return 0; fi
    sleep 1
  done
  nginx -T 2>&1
  ls -ld /home/labstatic /home/labstatic/htdocs /home/labphp /home/labphp/htdocs 2>/dev/null || true
  ls -la /home/labstatic/htdocs /home/labphp/htdocs 2>/dev/null || true
  cat /var/log/mpn/sites/*/error.log /tmp/site-probe 2>/dev/null || true
  return 1
}
probe static.example.test / 'mpn-default-page'
# Exercise reverse proxy via the real authenticated create handler.
mkdir -p /tmp/proxy-origin
printf 'alpine-proxy-ok\n' >/tmp/proxy-origin/index.html
chmod 0755 /tmp/proxy-origin
chmod 0644 /tmp/proxy-origin/index.html
cat >/etc/nginx/http.d/zz-ci-proxy-origin.conf <<'ORIGIN'
server {
    listen 127.0.0.1:18081;
    server_name _;
    root /tmp/proxy-origin;
}
ORIGIN
nginx -t
rc-service nginx reload
for i in $(seq 1 15); do
  if curl -fsS --max-time 2 http://127.0.0.1:18081/ | grep -Fxq alpine-proxy-ok; then break; fi
  sleep 1
done
curl -fsS --max-time 2 http://127.0.0.1:18081/ | grep -Fxq alpine-proxy-ok
csrf="$(curl -kfsS -b /tmp/cookies "$base/sites/new?kind=proxy" | sed -n 's/.*name="csrf" value="\([^"]*\)".*/\1/p' | head -n 1)"
test -n "$csrf"
curl -ksS -b /tmp/cookies -H "Origin: $base" --data-urlencode "csrf=$csrf" --data-urlencode kind=proxy --data-urlencode hosts=proxy.example.test --data-urlencode user=labproxy --data-urlencode upstream=http://127.0.0.1:18081 "$base/sites/add" -o /tmp/proxy-result
test -f /etc/nginx/http.d/mpn-site-proxy-example-test.conf || { cat /tmp/proxy-result; exit 1; }
probe proxy.example.test / '^alpine-proxy-ok$'
rpc '{"op":"site.info","site":"proxy-example-test"}' | grep -Eq '\\"running\\":[[:space:]]*true'
rpc '{"op":"site.remove","site":"proxy-example-test","purge":true}' | grep -q '"ok":true'
test ! -e /etc/nginx/http.d/mpn-site-proxy-example-test.conf
rm /etc/nginx/http.d/zz-ci-proxy-origin.conf
nginx -t
rc-service nginx reload
echo 'PASS: authenticated reverse proxy creation, HTTP response and removal'
# Native application types in the 512 MiB profile; never run as root.
apk add --no-cache nodejs python3 py3-pip setpriv
node_major="$(node --version | cut -d. -f1 | tr -d v)"
for kind in node python go; do
  csrf="$(curl -kfsS -b /tmp/cookies "$base/sites/new?kind=$kind" | sed -n 's/.*name="csrf" value="\([^"]*\)".*/\1/p' | head -n 1)"
  test -n "$csrf"
  site="$kind.example.test"
  name="$kind-example-test"
  user="lab$kind"
  curl -ksS -b /tmp/cookies -H "Origin: $base" --data-urlencode "csrf=$csrf" --data-urlencode "kind=$kind" --data-urlencode "hosts=$site" --data-urlencode "user=$user" --data-urlencode "node=$node_major" "$base/sites/add" -o "/tmp/$kind-result"
  test -f "/etc/nginx/http.d/mpn-site-$name.conf" || {
    /usr/local/bin/mpn site apply -name "$name" -apply || true
    cat "/var/log/mpn-app-$name.log" 2>/dev/null || true
    rc-service "mpn-app-$name" status || true
    ls -ld "/run/mpn-app/$name" "/usr/local/libexec/mpn-app-launchers" "/home/$user/htdocs" || true
    exit 1
  }
  case "$kind" in
    node) pattern='Node.js' ;;
    python) pattern='Python' ;;
    go)
      runuser -u "$user" -- sh -ec 'cat > "$HOME/htdocs/app"; chmod 0700 "$HOME/htdocs/app"' </opt/test/go-fixture
      rpc '{"op":"site.apply","site":"go-example-test"}' | grep -q '"ok":true'
      pattern='alpine-go'
      ;;
  esac
  probe "$site" / "$pattern"
  rc-service "mpn-app-$name" restart
  probe "$site" / "$pattern"
  uid="$(id -u "$user")"
  found=0
  for status in /proc/[0-9]*/status; do
    if awk -v u="$uid" '$1=="Uid:" && $2==u && $3==u && $4==u && $5==u {found=1} END {exit !found}' "$status" 2>/dev/null && grep -Eq '^NoNewPrivs:[[:space:]]+1$' "$status"; then found=1; fi
  done
  test "$found" = 1
  rpc "$(jq -nc --arg name "$name" '{op:"site.remove",site:$name,purge:true}')" | grep -q '"ok":true'
  test ! -e "/etc/init.d/mpn-app-$name"
  test ! -e "/run/mpn-app/$name"
  test ! -e "/home/$user"
done
echo 'PASS: native Node.js, Python and Go HTTP lifecycle and non-root process boundaries'
test "$(stat -c '%U:%G:%a' /home/labstatic/htdocs)" = labstatic:nginx:2750
csrf="$(curl -kfsS -b /tmp/cookies "$base/sites/new?kind=php" | sed -n 's/.*name="csrf" value="\([^"]*\)".*/\1/p' | head -n 1)"
test -n "$csrf"
curl -ksS -b /tmp/cookies -H "Origin: $base" --data-urlencode "csrf=$csrf" --data-urlencode kind=php --data-urlencode php=8.4 --data-urlencode hosts=php.example.test --data-urlencode user=labphp "$base/sites/add" -o /tmp/php-result
for i in $(seq 1 15); do test -S /run/php-fpm84/mpn-site-php-example-test.sock && break; sleep 1; done
test -S /run/php-fpm84/mpn-site-php-example-test.sock || { cat /tmp/php-result; exit 1; }
su -s /bin/sh -c 'printf "%s\n" "<?php echo phpversion();" > /home/labphp/htdocs/probe.php' labphp
probe php.example.test /probe.php '^8\.4\.'
rpc '{"op":"site.info","site":"php-example-test"}' | grep -Eq '\\"running\\":[[:space:]]*true'
# A malicious symlink in a static site's document root must not expose the other site's file.
su -s /bin/sh -c 'ln -s /home/labphp/htdocs/probe.php /home/labstatic/htdocs/cross.txt' labstatic
code="$(curl -sS -o /tmp/cross -w '%{http_code}' -H 'Host: static.example.test' http://127.0.0.1/cross.txt)"
test "$code" = 403 || test "$code" = 404
if su -s /bin/sh -c 'cat /home/labphp/htdocs/probe.php' labstatic; then exit 1; fi
rpc '{"op":"site.add","site":"unsupported","kind":"node","node":"99","hosts":["unsupported.example.test"],"user":"labnode"}' | grep -q '"ok":false'
rpc '{"op":"site.apply","site":"php-example-test"}' | grep -q '"ok":true'
probe php.example.test /probe.php '^8\.4\.'
# Test real SSH, SFTP and authenticated browser File Manager and Terminal.
# Do not expose SSH on an external interface, including IPv6.
awk '$2 ~ /:5606$/ && $4=="0A" { if ($2!="0100007F:5606") exit 1; found=1 } END {if (!found) exit 1}' /proc/net/tcp
if grep -Eq ':5606[[:space:]].*[[:space:]]0A[[:space:]]' /proc/net/tcp6; then exit 1; fi
printf '[127.0.0.1]:22022 %s\n' "$(cat /etc/ssh/ssh_host_ed25519_key.pub)" > /tmp/lab-known-hosts
chmod 644 /tmp/lab-known-hosts
panel_ssh() {
  runuser -u mpn-web -- ssh -n -p 22022 -o BatchMode=yes -o StrictHostKeyChecking=yes \
    -o UserKnownHostsFile=/tmp/lab-known-hosts -o IdentitiesOnly=yes -o ConnectTimeout=5 \
    -i /var/lib/mpn-web/ssh_ed25519 "labstatic@127.0.0.1" "$@"
}
if panel_ssh id; then exit 1; fi
sshpw="$(head -c 24 /dev/urandom | od -An -tx1 | tr -d ' \n')"
rpc "$(jq -nc --arg pw "$sshpw" '{op:"site.access",site:"static-example-test",enable:true,password:$pw}')" | jq -e '.ok' >/dev/null
test "$(panel_ssh 'id -un')" = labstatic
if panel_ssh 'cat /home/labphp/htdocs/probe.php'; then exit 1; fi
if panel_ssh 'echo "{}" | socat -t 2 - UNIX-CONNECT:/run/mpn/root.sock'; then exit 1; fi
staticpage="$base/sites/static-example-test"
csrf="$(curl -kfsS -b /tmp/cookies "$staticpage" | sed -n 's/.*name="csrf" value="\([^"]*\)".*/\1/p' | head -n 1)"
test -n "$csrf"
curl -kfsS -b /tmp/cookies "$staticpage/files?path=htdocs" -o /tmp/fm-page
grep -q index.html /tmp/fm-page
curl -ksS -b /tmp/cookies -H "Origin: $base" --data-urlencode "csrf=$csrf" \
  --data-urlencode dir=htdocs --data-urlencode name=alpine-fm.txt "$staticpage/files/newfile" -o /tmp/fm-create
test "$(stat -c '%U' /home/labstatic/htdocs/alpine-fm.txt)" = labstatic
panel_ssh 'printf AlpineSFTP > ~/htdocs/alpine-fm.txt'
test "$(curl -kfsS -b /tmp/cookies "$staticpage/files/download?path=htdocs/alpine-fm.txt")" = AlpineSFTP
curl -kfsS -b /tmp/cookies "$staticpage/terminal" -o /tmp/terminal-page
cookie="$(awk '$6=="__Host-mpn" {print $6 "=" $7}' /tmp/cookies)"
MPN_ALPINE_LAB=1 MPN_ALPINE_CSRF="$csrf" MPN_ALPINE_COOKIE="$cookie" MPN_ALPINE_SSH_PASSWORD="$sshpw" \
  /opt/test/web.test -test.run '^TestAlpineLabTerminal$' -test.v -test.timeout=45s
unset sshpw cookie
rc-service mpn-ssh restart
test "$(panel_ssh 'id -un')" = labstatic
rpc '{"op":"site.access","site":"static-example-test"}' | jq -e '.ok' >/dev/null
test "$(getent passwd labstatic | cut -d: -f7)" = /sbin/nologin
if panel_ssh id; then exit 1; fi
echo 'PASS: loopback SSH, real SFTP file manager, terminal WebSocket and access isolation'
# Verify real SQL and database isolation, not only the metadata.
rpc '{"op":"db.add","site":"php-example-test","name":"php_example_test_probe"}' >/tmp/db-created
jq -e '.ok == true' /tmp/db-created >/dev/null
dbpw="$(jq -r .output /tmp/db-created | sed -n 's/^  password: //p')"
test -n "$dbpw"
MYSQL_PWD="$dbpw" mariadb --protocol=SOCKET -u php_example_test_probe php_example_test_probe -N -e 'CREATE TABLE probe (id INT); INSERT INTO probe VALUES (42); SELECT id FROM probe' | grep -Fx 42
rpc '{"op":"db.add","site":"static-example-test","name":"static_example_test_probe"}' >/tmp/db-other
jq -e '.ok == true' /tmp/db-other >/dev/null
if MYSQL_PWD="$dbpw" mariadb --protocol=SOCKET -u php_example_test_probe static_example_test_probe -e 'SHOW TABLES'; then exit 1; fi
# The web handler must list the real DB records.
curl -kfsS -b /tmp/cookies "$base/sites/php-example-test/databases" -o /tmp/db-page
grep -q php_example_test_probe /tmp/db-page
rpc '{"op":"db.passwd","name":"php_example_test_probe"}' >/tmp/db-reset
jq -e '.ok == true' /tmp/db-reset >/dev/null
newpw="$(jq -r .output /tmp/db-reset | sed -n 's/^new password for .*:  //p')"
test -n "$newpw"
if MYSQL_PWD="$dbpw" mariadb --protocol=SOCKET -u php_example_test_probe php_example_test_probe -e 'SELECT id FROM probe'; then exit 1; fi
MYSQL_PWD="$newpw" mariadb --protocol=SOCKET -u php_example_test_probe php_example_test_probe -N -e 'SELECT id FROM probe' | grep -Fx 42
rpc '{"op":"db.remove","name":"static_example_test_probe"}' | grep -q '"ok":true'
test "$(mariadb -N -e "SELECT COUNT(*) FROM information_schema.schemata WHERE schema_name='static_example_test_probe'")" = 0
rpc '{"op":"db.add","site":"static-example-test","engine":"postgresql"}' | grep -q '"ok":false'
rpc '{"op":"db.remote","name":"php_example_test_probe","hosts":["%"]}' | grep -q 'operation not supported'
rm -f /tmp/db-created /tmp/db-other /tmp/db-reset
unset dbpw newpw
echo 'PASS: local MariaDB create/list/reset/remove and account isolation'
# Purge the PHP site's account and database; keep the static site's files when removing.
rpc '{"op":"site.remove","site":"php-example-test","purge":true}' | tee /tmp/remove-php | grep -q '"ok":true'
test ! -e /home/labphp && test ! -e /run/php-fpm84/mpn-site-php-example-test.sock
test ! -e /etc/php84/php-fpm.d/mpn-site-php-example-test.conf
test "$(mariadb -N -e "SELECT COUNT(*) FROM information_schema.schemata WHERE schema_name='php_example_test_probe'")" = 0
test "$(mariadb -N -e "SELECT COUNT(*) FROM mysql.user WHERE user='php_example_test_probe'")" = 0
if id labphp; then exit 1; fi
rpc '{"op":"site.remove","site":"static-example-test"}' | grep -q '"ok":true'
test -f /home/labstatic/htdocs/index.html
test ! -e /etc/nginx/http.d/mpn-site-static-example-test.conf
test ! -e /etc/nginx/http.d/mpn-site-php-example-test.conf
echo 'PASS: authenticated static/PHP website lifecycle and cross-site isolation'
# Install WordPress through the authenticated web handler. The response
# contains a generated admin password: never print it in CI.
csrf="$(curl -kfsS -b /tmp/cookies "$base/sites/new?kind=php" | sed -n 's/.*name="csrf" value="\([^"]*\)".*/\1/p' | head -n 1)"
test -n "$csrf"
curl -ksS --max-time 900 -b /tmp/cookies -H "Origin: $base" \
  --data-urlencode "csrf=$csrf" --data-urlencode kind=php --data-urlencode php=8.4 \
  --data-urlencode hosts=wp.example.test --data-urlencode user=labwp \
  --data-urlencode app=wordpress --data-urlencode wp_title=AlpineLab \
  --data-urlencode wp_admin=labadmin --data-urlencode wp_email=lab@example.test \
  --data-urlencode wp_locale=en_US "$base/sites/add" -o /tmp/wp-result
test -f /home/labwp/htdocs/wp-config.php
test "$(stat -c '%U:%a' /home/labwp/htdocs/wp-config.php)" = labwp:600
rpc '{"op":"db.list","site":"wp-example-test"}' | jq -e '.ok and (.output | fromjson | any((.Name // .name) == "wp_example_test"))' >/dev/null
wp() {
  runuser -u labwp -- env --chdir=/home/labwp/htdocs HOME=/home/labwp \
    php84 -d memory_limit=256M /usr/local/bin/wp-cli.phar --path=/home/labwp/htdocs --no-color "$@"
}
wp core is-installed
wp core verify-checksums --locale=en_US
post="$(wp post create --post_title=AlpinePanelPost --post_content=AlpinePanelContent42 --post_status=publish --porcelain)"
case "$post" in ''|*[!0-9]*) exit 1;; esac
# Set the Host and resolve locally, even if WordPress canonicalizes the URL.
wp_probe() {
  for i in $(seq 1 15); do
    if curl -fsS --noproxy '*' --resolve wp.example.test:80:127.0.0.1 --max-time 15 -L "http://wp.example.test/?p=$post" -o /tmp/wp-body && grep -Fq AlpinePanelContent42 /tmp/wp-body; then return 0; fi
    sleep 1
  done
  return 1
}
wp_probe
test "$(curl -sS -o /dev/null -w '%{http_code}' -H 'Host: wp.example.test' http://127.0.0.1/wp-config.php)" = 403
rc-service mariadb restart
rc-service php-fpm84 restart
rc-service nginx restart
wp_probe
# Use the authenticated SSL form; trust this disposable certificate
# explicitly, never bypass validation for the actual website.
csrf="$(curl -kfsS -b /tmp/cookies "$base/sites/wp-example-test/ssl" | sed -n 's/.*name="csrf" value="\([^"]*\)".*/\1/p' | head -n 1)"
test -n "$csrf"
openssl req -x509 -newkey ec -pkeyopt ec_paramgen_curve:prime256v1 -nodes -days 2 \
  -subj /CN=wp.example.test -addext subjectAltName=DNS:wp.example.test \
  -keyout /tmp/site.key -out /tmp/site.crt >/dev/null 2>&1
curl -ksS -b /tmp/cookies -H "Origin: $base" --data-urlencode "csrf=$csrf" \
  --data-urlencode key@/tmp/site.key --data-urlencode cert@/tmp/site.crt \
  --data-urlencode allow_untrusted=1 "$base/sites/wp-example-test/ssl/custom" -o /tmp/ssl-result
rpc '{"op":"site.sslinfo","site":"wp-example-test"}' | jq -e '.ok and (.output | fromjson | .mode=="custom" and .covers)' >/dev/null
test "$(stat -c '%U:%a' /etc/mpn/certs/wp-example-test/privkey.pem)" = root:600
test "$(stat -c '%U:%a' /etc/mpn/certs/wp-example-test)" = root:700
https_probe() {
  for i in $(seq 1 15); do
    if curl -fsS --noproxy '*' --resolve wp.example.test:443:127.0.0.1 --cacert /tmp/site.crt \
      --max-time 15 -L "https://wp.example.test/?p=$post" -o /tmp/wp-tls-body && grep -Fq AlpinePanelContent42 /tmp/wp-tls-body; then return 0; fi
    sleep 1
  done
  return 1
}
https_probe
rpc '{"op":"site.sslredirect","site":"wp-example-test","redirect":true}' | grep -q '"ok":true'
for i in $(seq 1 15); do
  code="$(curl -sS -H 'Host: wp.example.test' -o /dev/null -w '%{http_code}' http://127.0.0.1/)"
  test "$code" = 301 && break
  sleep 1
done
test "$code" = 301
rpc '{"op":"site.sslredirect","site":"wp-example-test","redirect":false}' | grep -q '"ok":true'
wp_probe
rpc '{"op":"site.apply","site":"wp-example-test"}' | grep -q '"ok":true'
https_probe
rc-service nginx restart
https_probe
rpc '{"op":"site.ssl","site":"wp-example-test"}' | grep -q 'operation not supported'
rpc '{"op":"site.ssloff","site":"wp-example-test"}' | grep -q '"ok":true'
test ! -d /etc/mpn/certs/wp-example-test
wp_probe
rpc '{"op":"site.csr","site":"wp-example-test","algo":"ecdsa"}' | jq -e '.ok and (.output | contains("BEGIN CERTIFICATE REQUEST"))' >/dev/null
test "$(stat -c '%U:%a' /etc/mpn/certs/wp-example-test/pending.key)" = root:600
echo 'PASS: custom HTTPS, redirect, reapply, restart, CSR and SSL removal'
# Create a private SQLite database through the authenticated panel.
apk add --no-cache sqlite
csrf="$(curl -kfsS -b /tmp/cookies "$base/sites/wp-example-test/databases" | sed -n 's/.*name="csrf" value="\([^"]*\)".*/\1/p' | head -n 1)"
test -n "$csrf"
curl -ksS --max-time 120 -b /tmp/cookies -H "Origin: $base" --data-urlencode "csrf=$csrf" --data-urlencode site=wp-example-test --data-urlencode engine=sqlite --data-urlencode name=lab_db "$base/databases/add" -o /tmp/sqlite-create
sq="/home/labwp/.mpn-sqlite/lab_db.sqlite3"
test "$(stat -c '%U:%a' "$sq")" = labwp:600
test "$(stat -c '%U:%a' /home/labwp/.mpn-sqlite)" = labwp:700
runuser -u labwp -- sqlite3 "$sq" 'CREATE TABLE items(n INTEGER); INSERT INTO items VALUES(42);'
curl -kfsS --max-time 20 -b /tmp/cookies "$base/databases/sqlite?site=wp-example-test&name=lab_db&table=items" -o /tmp/sqlite-browser
grep -Fq '>42</td>' /tmp/sqlite-browser
grep -Fq 'items' /tmp/sqlite-browser

rpc '{"op":"db.sqlite.list","site":"wp-example-test"}' | jq -e '.ok and (.output | fromjson | any(.ID=="lab_db"))' >/dev/null
rpc '{"op":"db.sqlite.create","site":"wp-example-test","name":"../other"}' | jq -e '.ok == false' >/dev/null
if /usr/local/bin/mpn sqlite-worker list wp-example-test labwp ''; then exit 1; fi
# Back up a real WordPress website with a file and its database.
runuser -u labwp -- sh -c 'echo AlpineBackupOriginal > /home/labwp/htdocs/backup-probe.txt'
csrf="$(curl -kfsS -b /tmp/cookies "$base/sites/wp-example-test/backups" | sed -n 's/.*name="csrf" value="\([^"]*\)".*/\1/p' | head -n 1)"
test -n "$csrf"
curl -ksS --max-time 120 -b /tmp/cookies -H "Origin: $base" --data-urlencode "csrf=$csrf" \
  --data-urlencode site=wp-example-test "$base/backups/create" -o /tmp/backup-result
rpc '{"op":"backup.list","site":"wp-example-test"}' >/tmp/backup-list
stamp="$(jq -er '.output | fromjson | map(select((.State // .state) == "ok")) | last | (.Backup // .backup)' /tmp/backup-list)"
backupdir="/var/backups/mpn/wp-example-test/$stamp"
test -f "$backupdir/MANIFEST"
test "$(stat -c '%U:%a' "$backupdir")" = root:700
test "$(stat -c '%U:%a' /etc/mpn/backup.key)" = root:600
grep -q '^mac=' "$backupdir/MANIFEST"
grep -Fxq 'sqlite=lab_db' "$backupdir/MANIFEST"
test -f "$backupdir/sqlite-lab_db.sqlite3.gz"
/usr/local/bin/mpn backup verify -site wp-example-test -backup "$stamp"
runuser -u labwp -- sh -c 'echo ChangedFile > /home/labwp/htdocs/backup-probe.txt'
wp post update "$post" --post_content=ChangedDatabase >/dev/null
cp "$backupdir/files.tar.gz" /tmp/original.tar.gz
printf 'tampered' >> "$backupdir/files.tar.gz"
if /usr/local/bin/mpn backup verify -site wp-example-test -backup "$stamp"; then exit 1; fi
rpc '{"op":"backup.restore","site":"wp-example-test","backup":"latest","files":true,"databases":["wp_example_test"]}' | jq -e '.ok == false' >/dev/null
grep -Fxq ChangedFile /home/labwp/htdocs/backup-probe.txt
test "$(wp post get "$post" --field=post_content)" = ChangedDatabase
cat /tmp/original.tar.gz > "$backupdir/files.tar.gz"
# A bad database must be detected before touching even a valid file archive.
cp "$backupdir/wp_example_test.sql.gz" /tmp/original.sql.gz
printf 'tampered' >> "$backupdir/wp_example_test.sql.gz"
rpc '{"op":"backup.restore","site":"wp-example-test","backup":"latest","files":true,"databases":["wp_example_test"]}' | jq -e '.ok == false' >/dev/null
grep -Fxq ChangedFile /home/labwp/htdocs/backup-probe.txt
test "$(wp post get "$post" --field=post_content)" = ChangedDatabase
cat /tmp/original.sql.gz > "$backupdir/wp_example_test.sql.gz"
# Simulate actual data loss, not merely editing the existing files and rows.
# Restore is an overlay of an existing provisioned site, not a bare-server import.
runuser -u labwp -- rm /home/labwp/htdocs/index.php /home/labwp/htdocs/backup-probe.txt
wp post delete "$post" --force >/dev/null
test ! -e /home/labwp/htdocs/index.php
test ! -e /home/labwp/htdocs/backup-probe.txt
if wp post get "$post" --field=post_content >/dev/null 2>&1; then exit 1; fi
runuser -u labwp -- sh -c 'echo RetainNewFile > /home/labwp/htdocs/after-backup.txt'
curl -ksS --max-time 120 -b /tmp/cookies -H "Origin: $base" --data-urlencode "csrf=$csrf" \
  --data-urlencode site=wp-example-test --data-urlencode "backup=$stamp" \
  --data-urlencode confirm=wp-example-test --data-urlencode files=on \
  --data-urlencode database=wp_example_test "$base/backups/restore" -o /tmp/restore-result
grep -Fxq AlpineBackupOriginal /home/labwp/htdocs/backup-probe.txt
grep -Fxq RetainNewFile /home/labwp/htdocs/after-backup.txt
wp core verify-checksums --locale=en_US
wp_probe
rc-service mariadb restart
rc-service php-fpm84 restart
rc-service nginx restart
wp_probe
test "$(stat -c '%U:%a' /home/labwp/htdocs/wp-config.php)" = labwp:600
runuser -u labwp -- sqlite3 "$sq" 'INSERT INTO items VALUES(43);'
cp "$backupdir/sqlite-lab_db.sqlite3.gz" /tmp/original.sqlite.gz
printf 'tampered' >> "$backupdir/sqlite-lab_db.sqlite3.gz"
rpc "$(jq -nc --arg stamp "$stamp" '{op:"db.sqlite.restore",site:"wp-example-test",backup:$stamp,name:"lab_db",sqlite_as:"recovered"}')" | jq -e '.ok == false' >/dev/null
test ! -e /home/labwp/.mpn-sqlite/recovered.sqlite3
cat /tmp/original.sqlite.gz > "$backupdir/sqlite-lab_db.sqlite3.gz"
curl -ksS --max-time 120 -b /tmp/cookies -H "Origin: $base" --data-urlencode "csrf=$csrf" --data-urlencode site=wp-example-test --data-urlencode "backup=$stamp" --data-urlencode confirm=wp-example-test --data-urlencode sqlite=lab_db --data-urlencode sqlite_as=recovered "$base/backups/restore" -o /tmp/sqlite-restore
test "$(runuser -u labwp -- sqlite3 /home/labwp/.mpn-sqlite/recovered.sqlite3 'SELECT n FROM items;')" = 42
test "$(runuser -u labwp -- sqlite3 "$sq" 'SELECT COUNT(*) FROM items;')" = 2
rpc "$(jq -nc --arg stamp "$stamp" '{op:"db.sqlite.restore",site:"wp-example-test",backup:$stamp,name:"lab_db",sqlite_as:"recovered"}')" | jq -e '.ok == false' >/dev/null
echo 'PASS: SQLite website UI, signed archive, tamper rejection, and restore to new ID'
echo 'PASS: local signed backup, tamper refusal and WordPress files/database restore'
rpc '{"op":"site.remove","site":"wp-example-test","purge":true}' | grep -q '"ok":true'
test ! -e /home/labwp
test ! -e /etc/mpn/certs/wp-example-test
test "$(mariadb -N -e "SELECT COUNT(*) FROM mysql.user WHERE user='wp_example_test'")" = 0
test "$(mariadb -N -e "SELECT COUNT(*) FROM information_schema.schemata WHERE schema_name='wp_example_test'")" = 0
rm -f /tmp/wp-result /tmp/wp-body
echo 'PASS: panel WordPress install, real post, restart persistence and purge'
rc-service mpn-web restart
wait_web
test "$(curl -ksS -b /tmp/cookies -o /dev/null -w '%{http_code}' "$base/dashboard")" = 200
rc-service mpn-web stop
rc-service mpn-root stop
rc-service mpn-root start
rc-service mpn-web start
wait_web
rpc '{"op":"services.status"}' | grep -q '"ok":true'
rc-service mpn-web stop
rc-service mpn-root stop
rc-service mpn-ssh stop
rc-service php-fpm84 stop
rc-service mariadb stop
rc-service nginx stop
echo 'PASS: OpenRC panel, HTTPS login, restart, root RPC and privilege boundaries'
ALPINE
grep -Fxq 'PASS: OpenRC panel, HTTPS login, restart, root RPC and privilege boundaries' "$RUNNER_TEMP/panel-lab/report.log"
grep -Fxq 'PASS: authenticated static/PHP website lifecycle and cross-site isolation' "$RUNNER_TEMP/panel-lab/report.log"
grep -Fxq 'PASS: loopback SSH, real SFTP file manager, terminal WebSocket and access isolation' "$RUNNER_TEMP/panel-lab/report.log"
grep -Fxq 'PASS: local MariaDB create/list/reset/remove and account isolation' "$RUNNER_TEMP/panel-lab/report.log"
grep -Fxq 'PASS: panel WordPress install, real post, restart persistence and purge' "$RUNNER_TEMP/panel-lab/report.log"
grep -Fxq 'PASS: custom HTTPS, redirect, reapply, restart, CSR and SSL removal' "$RUNNER_TEMP/panel-lab/report.log"
grep -Fxq 'PASS: local signed backup, tamper refusal and WordPress files/database restore' "$RUNNER_TEMP/panel-lab/report.log"
grep -Fxq 'PASS: SQLite website UI, signed archive, tamper rejection, and restore to new ID' "$RUNNER_TEMP/panel-lab/report.log"
