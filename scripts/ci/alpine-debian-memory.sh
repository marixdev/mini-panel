#!/bin/sh
# Comparable userspace benchmark, not a booted VPS or production install.
set -eu
export LC_ALL=C
. /etc/os-release
case "$ID" in
  alpine)
    apk add --no-cache nginx php84 php84-fpm php84-opcache php84-mysqli mariadb mariadb-client curl
    addgroup -S mpn-web
    adduser -S -D -H -s /bin/sh -G mpn-web mpn-web
    addgroup -S benchweb
    adduser -S -D -H -s /bin/sh -G benchweb benchweb
    fpm=/usr/sbin/php-fpm84
    php=/usr/bin/php84
    ;;
  debian)
    export DEBIAN_FRONTEND=noninteractive
    printf '#!/bin/sh\nexit 101\n' >/usr/sbin/policy-rc.d
    chmod 755 /usr/sbin/policy-rc.d
    apt-get update -qq
    apt-get install -y --no-install-recommends nginx php8.4-fpm php8.4-cli php8.4-opcache php8.4-mysql mariadb-server mariadb-client curl
    useradd -r -U -M -s /bin/sh mpn-web
    useradd -r -U -M -s /bin/sh benchweb
    fpm=/usr/sbin/php-fpm8.4
    php=/usr/bin/php8.4
    ;;
  *) exit 2 ;;
esac
test "$(cat /sys/fs/cgroup/memory.max)" = 536870912
test "$(cat /sys/fs/cgroup/memory.swap.max)" = 0
mkdir -p /w/db /w/db-run /w/www /var/lib/mpn /var/lib/mpn-web /run/mpn
chmod 755 /w /w/www /run/mpn
chown mysql:mysql /w/db /w/db-run
chown mpn-web:mpn-web /var/lib/mpn-web
chmod 750 /var/lib/mpn-web
install -m 755 /opt/test/mpn /usr/local/bin/mpn
/usr/local/bin/mpn tune -ram 512 -cpus 1 > /w/profile.txt
cat /w/profile.txt
setting() {
  awk -v k="$1" 'BEGIN {FS="="} {a=$1; gsub(/[[:space:]]/,"",a); if(a==k){v=$2; gsub(/[[:space:]]/,"",v); print v; exit}}' /w/profile.txt
}
bp="$(setting innodb_buffer_pool_size)"
conn="$(setting max_connections)"
tmp="$(setting tmp_table_size)"
children="$(setting pm.max_children)"
phpmem="$(setting 'php_admin_value[memory_limit]')"
opcache="$(setting opcache.memory_consumption)"
idle="$(setting pm.process_idle_timeout)"
requests="$(setting pm.max_requests)"
test "$bp:$conn:$tmp:$children:$phpmem:$opcache:$idle:$requests" = '48M:20:8M:2:128M:32:5s:250' 
mariadb-install-db --no-defaults --user=mysql --datadir=/w/db --skip-test-db >/w/db-init.log 2>&1
mariadbd --no-defaults --user=mysql --datadir=/w/db --socket=/w/db-run/db.sock --pid-file=/w/db-run/db.pid \
  --skip-networking --innodb-buffer-pool-size="$bp" --key-buffer-size=8M --aria-pagecache-buffer-size=16M --table-open-cache=256 --thread-cache-size=4 --max-connections="$conn" --tmp-table-size="$tmp" --max-heap-table-size="$tmp" --performance-schema=OFF \
  --log-error=/w/db-run/error.log &
dbpid=$!
trap 'cat /w/db-run/error.log /w/php.log /w/nginx.log /w/root.log /w/web.log 2>/dev/null || true; kill "$dbpid" 2>/dev/null || true' EXIT
for i in $(seq 1 40); do
  if mariadb-admin --no-defaults --socket=/w/db-run/db.sock ping >/dev/null 2>&1; then break; fi
  sleep 1
done
mariadb --no-defaults --socket=/w/db-run/db.sock -e "CREATE DATABASE bench; CREATE TABLE bench.probe (id INT PRIMARY KEY); INSERT INTO bench.probe VALUES (42); CREATE USER 'bench'@'localhost' IDENTIFIED BY 'bench-only-test'; GRANT SELECT ON bench.* TO 'bench'@'localhost';"
cat >/w/fpm.conf <<FPM
[global]
pid = /w/fpm.pid
error_log = /w/php.log
[bench]
user = benchweb
group = benchweb
listen = /w/php.sock
listen.owner = benchweb
listen.group = benchweb
listen.mode = 0660
pm = ondemand
pm.max_children = $children
pm.process_idle_timeout = $idle
pm.max_requests = $requests
php_admin_value[memory_limit] = $phpmem
FPM
"$fpm" -y /w/fpm.conf -d opcache.memory_consumption="$opcache" -F >/w/fpm-out.log 2>&1 &
fpmpid=$!
cat >/w/www/index.php <<'PHP'
<?php
$db = new mysqli('localhost', 'bench', 'bench-only-test', 'bench', 0, '/w/db-run/db.sock');
echo $db->query('SELECT id FROM probe')->fetch_row()[0];
PHP
cat >/w/nginx.conf <<'NGINX'
user benchweb;
worker_processes 1;
pid /w/nginx.pid;
error_log /w/nginx.log;
events { worker_connections 1024; }
http {
    access_log off;
    server {
        listen 127.0.0.1:18080;
        root /w/www;
        location = /index.php {
            include /etc/nginx/fastcgi_params;
            fastcgi_param SCRIPT_FILENAME /w/www/index.php;
            fastcgi_pass unix:/w/php.sock;
        }
    }
}
NGINX
nginx -t -c /w/nginx.conf
nginx -c /w/nginx.conf
printf 'bench-only-password-42\n' | /usr/local/bin/mpn web passwd -stdin
/usr/local/bin/mpn root >/w/root.log 2>&1 &
rootpid=$!
su -s /bin/sh -c 'exec /usr/local/bin/mpn web -listen 127.0.0.1:2610' mpn-web >/w/web.log 2>&1 &
webpid=$!
for i in $(seq 1 30); do
  if curl -fsS --max-time 2 http://127.0.0.1:2610/login >/dev/null && [ "$(curl -fsS --max-time 2 http://127.0.0.1:18080/index.php)" = 42 ]; then break; fi
  sleep 1
done
curl -fsS http://127.0.0.1:2610/login >/dev/null
test "$(curl -fsS http://127.0.0.1:18080/index.php)" = 42
echo "VERSIONS os=$PRETTY_NAME arch=$(uname -m)"
nginx -v 2>&1
"$php" -v | head -n 1
mariadbd --version
sample() {
  current="$(cat /sys/fs/cgroup/memory.current)"
  anon="$(awk '$1=="anon"{print $2}' /sys/fs/cgroup/memory.stat)"
  inactive="$(awk '$1=="inactive_file"{print $2}' /sys/fs/cgroup/memory.stat)"
  working=$((current-inactive))
  printf 'SAMPLE,%s,%s,%s,%s,%s,%s\n' "$ID" "$(uname -m)" "$1" "$current" "$anon" "$working"
}
# Drop neither caches nor artificially tune one distribution differently.
# Anonymous bytes and current minus inactive_file are both reported.
echo 'FIELDS,os,arch,phase,cgroup_bytes,anon_bytes,working_set_estimate_bytes'
sleep 15
sample idle
for i in $(seq 1 100); do
  test "$(curl -fsS --max-time 5 http://127.0.0.1:18080/index.php)" = 42
  curl -fsS --max-time 5 http://127.0.0.1:2610/login >/dev/null
  if [ "$((i%20))" = 0 ]; then sample "warm-$i"; fi
done
(for i in $(seq 1 50); do test "$(curl -fsS --max-time 10 http://127.0.0.1:18080/index.php)" = 42; done) &
p1=$!
(for i in $(seq 1 50); do test "$(curl -fsS --max-time 10 http://127.0.0.1:18080/index.php)" = 42; done) &
p2=$!
for i in $(seq 1 5); do sample "parallel-$i"; sleep 1; done
wait "$p1"
wait "$p2"
sleep 15
sample recovered
cat /sys/fs/cgroup/memory.events
test "$(awk '$1=="oom_kill"{print $2}' /sys/fs/cgroup/memory.events)" = 0
kill -0 "$dbpid" "$fpmpid" "$rootpid" "$webpid"
nginx -s quit -c /w/nginx.conf
kill "$webpid" "$rootpid" "$fpmpid" "$dbpid" 2>/dev/null || true
wait 2>/dev/null || true
trap - EXIT
echo 'PASS: identical synthetic workload completed within 512 MiB, no OOM'
