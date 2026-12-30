#!/usr/bin/env bash
set -euo pipefail
# Dedicated ephemeral CI container: namespace setup requires CAP_SYS_ADMIN and NET_ADMIN.
docker run --rm --init -i --memory=512m --memory-swap=512m --cpus=1 \
  --cap-add SYS_ADMIN --cap-add NET_ADMIN --security-opt seccomp=unconfined --security-opt apparmor=unconfined \
  -v "$RUNNER_TEMP/apache-lab:/opt/test:ro" alpine:3.25 sh -es <<'ALPINE'
set -eu
apk add --no-cache openrc util-linux jq nginx nginx-openrc shadow runuser curl setpriv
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
rc-service nginx start
addgroup -S mpn-site-ssh
install -m 0755 /opt/test/mpn /usr/local/bin/mpn
trap 'cat /var/log/mpn-apache-*.log 2>/dev/null || true' EXIT
probe() {
  for i in $(seq 1 15); do
    if curl -fsS --max-time 3 -H "Host: $1" "http://127.0.0.1$2" > /tmp/apache-response && grep -Fq "$3" /tmp/apache-response; then return 0; fi
    sleep 1
  done
  cat /tmp/apache-response /var/log/mpn/sites/*/error.log 2>/dev/null || true
  return 1
}
mpn services install -key php-8.4 -apply
mpn site add -name hybrid -user hybrid -kind php -php 8.4 -host hybrid.example.test
mpn site apply -name hybrid -apply
printf '%s\n' '<?php echo "HYBRID_OK";' | runuser -u hybrid -- tee /home/hybrid/htdocs/index.php >/dev/null
probe hybrid.example.test / HYBRID_OK
mpn site set -name hybrid -php-backend apache -apply
test -L /etc/runlevels/default/mpn-apache-hybrid
rc-service mpn-apache-hybrid status
test "$(stat -c '%u:%G:%a' /run/mpn-apache-front/hybrid.sock)" = '0:nginx:660'
probe hybrid.example.test /index.php HYBRID_OK
# Apache-only rule; nginx PHP did not read .htaccess.
printf '%s\n' 'RewriteEngine On' 'RewriteRule ^pretty$ index.php [L]' | runuser -u hybrid -- tee /home/hybrid/htdocs/.htaccess >/dev/null
probe hybrid.example.test /pretty HYBRID_OK
# The host cannot reach Apache's private TCP listener.
if curl -fsS --max-time 2 http://127.0.0.1:8081/; then exit 1; fi
mpn site add -name other -user other -kind php -php 8.4 -host other.example.test -php-backend apache
mpn site apply -name other -apply
printf '%s\n' '<?php echo "OTHER_ONLY";' | runuser -u other -- tee /home/other/htdocs/index.php >/dev/null
probe other.example.test /index.php OTHER_ONLY
if runuser -u other -- curl --max-time 2 --unix-socket /run/mpn-apache-front/hybrid.sock -fsS -H 'Host: hybrid.example.test' http://localhost/; then exit 1; fi
printf '%s\n' 'OTHER_PRIVATE' | runuser -u other -- tee /home/other/htdocs/private.txt >/dev/null
runuser -u hybrid -- ln -s /home/other/htdocs/private.txt /home/hybrid/htdocs/other.txt
if curl -fsS -H 'Host: hybrid.example.test' http://127.0.0.1/other.txt | grep -F OTHER_PRIVATE; then exit 1; fi
mpn services status -json | jq -e '.[] | select(.key == "mpn-apache-hybrid" and .active)'
mpn site set -name hybrid -php-backend nginx -apply
test ! -e /etc/init.d/mpn-apache-hybrid
test ! -e /run/mpn-apache-front/hybrid.sock
probe hybrid.example.test /index.php HYBRID_OK
probe other.example.test /index.php OTHER_ONLY
mpn site remove -name other -purge -apply
test ! -e /etc/init.d/mpn-apache-other
test ! -e /run/mpn-apache-front/other.sock
ALPINE
