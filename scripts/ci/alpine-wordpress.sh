#!/bin/sh
# Disposable Alpine CI only. This does not install WordPress on a real VPS
# or pretend that the existing Debian Mini Panel site installer supports Alpine.
set -eu
test -f /.dockerenv
test "$(id -u)" = 0
grep -q '^ID=alpine$' /etc/os-release
test "$(cat /sys/fs/cgroup/memory.max)" = 536870912
test "$(cat /sys/fs/cgroup/memory.swap.max)" = 0
echo "=== Install WordPress runtime in the limited Alpine container ==="
apk add --no-cache openssl tar php84-phar php84-curl php84-mbstring php84-openssl \
  php84-tokenizer php84-xml php84-dom php84-simplexml php84-zip php84-session \
  php84-ctype php84-iconv php84-fileinfo php84-gd php84-posix php84-xmlreader php84-xmlwriter
# Use Mini Panel's pinned WP-CLI release and checksum, not an unaudited installer.
curl -fsSL --retry 3 -o /usr/local/bin/wp-cli.phar \
  https://github.com/wp-cli/wp-cli/releases/download/v2.12.0/wp-cli-2.12.0.phar
echo 'be928f6b8ca1e8dfb9d2f4b75a13aa4aee0896f8a9a0a1c45cd5d2c98605e6172e6d014dda2e27f88c98befc16c040cbb2bd1bfa121510ea5cdf5f6a30fe8832  /usr/local/bin/wp-cli.phar' | sha512sum -c -
chmod 0755 /usr/local/bin/wp-cli.phar
root=/var/www/mpn-wp-lab
home=/var/lib/mpn-wp-lab
adduser -D -h "$home" -s /bin/sh mpn-wp-lab
mkdir -p "$root" "$home/download"
chown mpn-wp-lab:mpn-wp-lab "$root" "$home/download"
chmod 0755 "$root"
chmod 0700 "$home" "$home/download"
dbpass="$(openssl rand -hex 24)"
adminpass="$(openssl rand -hex 24)"
mariadb -e "CREATE DATABASE mpn_wp_lab; CREATE USER 'mpn_wp_lab'@'127.0.0.1' IDENTIFIED BY '$dbpass'; GRANT ALL ON mpn_wp_lab.* TO 'mpn_wp_lab'@'127.0.0.1';"
# WP-CLI's in-process archive extractor needs more than Alpine's stock
# 128 MiB CLI cap. Keep the site FPM cap and the container cap unchanged.
# Mini Panel normally allows 512M for WP-CLI; use 256M for this small-host lab.
wp() {
  # All callers supply fixed commands and hex-only generated secrets in this lab.
  su -s /bin/sh -c "/usr/bin/php84 -d memory_limit=256M /usr/local/bin/wp-cli.phar --path=$root --no-color $*" mpn-wp-lab
}
wp cli version
echo "WP-CLI PHP memory limit: $(php84 -d memory_limit=256M -r 'echo ini_get("memory_limit");')"
echo "before_wp_download_memory_current=$(cat /sys/fs/cgroup/memory.current)"
# WP-CLI 2.12's PharData extraction truncated long tar paths in the
# preceding Alpine run. Preserve WP-CLI's archive download/MD5 check but
# extract with GNU tar as the site user, outside the public document root.
# Pin the same WordPress release from both prior runs for reproducibility.
wpver=7.2
su -s /bin/sh -c "/usr/bin/php84 -d memory_limit=256M /usr/local/bin/wp-cli.phar --path=$home/download --no-color core download --version=$wpver --locale=en_US --no-extract" mpn-wp-lab
su -s /bin/sh -c "set -eu; set -- $home/download/*.tar.gz; test \"\$#\" = 1; test -f \"\$1\"; tar xzf \"\$1\" --strip-components=1 --no-same-owner --no-same-permissions -C $root; rm -f \"\$1\"" mpn-wp-lab
echo "after_wp_download_memory_current=$(cat /sys/fs/cgroup/memory.current)"
wp core verify-checksums --version="$wpver" --locale=en_US
test "$(wp core version)" = "$wpver"
echo "=== MariaDB TCP loopback preflight ==="
test "$(mariadb -N -e 'SELECT @@skip_networking')" = 0
test "$(mariadb -N -e 'SELECT @@bind_address')" = 127.0.0.1
# Use the same host, user and database that WordPress will use.
MYSQL_PWD="$dbpass" mariadb --protocol=TCP -h 127.0.0.1 -u mpn_wp_lab mpn_wp_lab -N -e 'SELECT 1' | grep -Fx 1
wp config create --dbname=mpn_wp_lab --dbuser=mpn_wp_lab --dbpass="$dbpass" --dbhost=127.0.0.1
chmod 0600 "$root/wp-config.php"
wp core install --url=https://127.0.0.1:18443 --title=AlpineLab --admin_user=labadmin --admin_password="$adminpass" --admin_email=lab@example.invalid --skip-email
wp core is-installed
wp core version
post="$(wp post create --post_title=AlpineLabPost42 --post_content=AlpineLabContent42 --post_status=publish --porcelain)"
case "$post" in ''|*[!0-9]*) echo "unexpected post ID" >&2; exit 1;; esac

# Site runs as its own UID; only nginx can reach the private FPM socket.
cat >/etc/php84/php-fpm.d/mpn-wp-lab.conf <<'POOL'
[mpn-wp-lab]
user = mpn-wp-lab
group = mpn-wp-lab
listen = /run/mpn-alpine/wp.sock
listen.owner = nginx
listen.group = nginx
listen.mode = 0660
pm = ondemand
pm.max_children = 4
pm.process_idle_timeout = 10s
php_admin_value[memory_limit] = 128M
POOL
# Omit the stock and prior fixture pools to measure a single site only.
rm -f /etc/php84/php-fpm.d/www.conf /etc/php84/php-fpm.d/mpn-alpine-lab.conf
rm -f /etc/nginx/http.d/mpn-alpine-lab.conf
# Stock nginx auto detects host rather than container quotas.
sed -i 's/^worker_processes auto;/worker_processes 1;/' /etc/nginx/nginx.conf
mkdir -p /etc/nginx/mpn-lab-tls
openssl req -x509 -newkey ec -pkeyopt ec_paramgen_curve:prime256v1 -nodes -days 1 \
  -subj /CN=127.0.0.1 -addext subjectAltName=IP:127.0.0.1 \
  -keyout /etc/nginx/mpn-lab-tls/key.pem -out /etc/nginx/mpn-lab-tls/cert.pem >/dev/null 2>&1
chmod 0600 /etc/nginx/mpn-lab-tls/key.pem
cat >/etc/nginx/http.d/mpn-wp-lab.conf <<'NGINX'
server {
    listen 127.0.0.1:18443 ssl;
    ssl_certificate /etc/nginx/mpn-lab-tls/cert.pem;
    ssl_certificate_key /etc/nginx/mpn-lab-tls/key.pem;
    root /var/www/mpn-wp-lab;
    index index.php;
    location = /wp-config.php { deny all; }
    location / { try_files $uri $uri/ /index.php?$args; }
    location ~ \.php$ {
        try_files $uri =404;
        include fastcgi_params;
        fastcgi_param SCRIPT_FILENAME $document_root$fastcgi_script_name;
        fastcgi_param HTTPS on;
        fastcgi_pass unix:/run/mpn-alpine/wp.sock;
    }
}
NGINX
php-fpm84 -t
nginx -t
rc-service php-fpm84 restart
rc-service nginx restart
# No insecure TLS bypass: verify the local certificate and IP SAN.
fetch() {
  curl -fsS --max-time 30 --retry 5 --retry-connrefused -L \
    --cacert /etc/nginx/mpn-lab-tls/cert.pem "$1" -o /tmp/mpn-wordpress-body
}
probe() {
  fetch "https://127.0.0.1:18443/?p=$post"
  grep -Fq AlpineLabContent42 /tmp/mpn-wordpress-body
}
probe
# Confirm data survives service restart rather than just a static welcome screen.
rc-service mariadb restart
rc-service php-fpm84 restart
rc-service nginx restart
probe
sleep 15
echo "=== Cgroup RAM: bytes, includes container processes and page cache (not VPS RAM) ==="
echo "idle_memory_current=$(cat /sys/fs/cgroup/memory.current)"
echo "idle_anon=$(awk '$1=="anon" {print $2}' /sys/fs/cgroup/memory.stat)"
for n in 1 2 3 4 5 6 7 8 9 10; do probe; done
echo "after_10_serial_requests_memory_current=$(cat /sys/fs/cgroup/memory.current)"
echo "after_10_serial_requests_anon=$(awk '$1=="anon" {print $2}' /sys/fs/cgroup/memory.stat)"
echo "whole_container_peak=$(cat /sys/fs/cgroup/memory.peak)"
cat /sys/fs/cgroup/memory.events
test "$(awk '$1=="oom_kill" {print $2}' /sys/fs/cgroup/memory.events)" = 0
echo "PASS: verified WP-CLI, installed WordPress, created a post, HTTPS through Nginx/PHP-FPM/MariaDB, restart persistence, 512MiB/1CPU/no swap"
