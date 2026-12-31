#!/usr/bin/env bash
set -euo pipefail
docker run --rm --init -i --memory=512m --memory-swap=512m --cpus=1 -v "$RUNNER_TEMP/php-lab:/opt/test:ro" alpine:3.25 sh -es <<'ALPINE'
set -eu
apk add --no-cache openrc curl jq shadow runuser
printf '\nrc_sys="docker"\n' >> /etc/rc.conf
mkdir -p /run/openrc /var/lib/mpn
printf 'default\n' >/run/openrc/softlevel
install -m 0755 /opt/test/mpn /usr/local/bin/mpn
for ver in 8.3 8.4 8.5; do
 mpn services install -key "php-$ver" -apply
 bin="php$(echo "$ver" | tr -d .)"
 "$bin" -r 'foreach (["bcmath","exif","ftp","intl","soap","sockets","redis","memcached"] as $m) { if (!extension_loaded($m)) {fwrite(STDERR,"missing $m\n"); exit(1);} }'
done
echo 'PASS: optional PHP packages 8.3–8.5'
ALPINE
docker run --rm --init -i --memory=512m --memory-swap=512m --cpus=1 -v "$RUNNER_TEMP/php-lab:/opt/test:ro" alpine:3.25 sh -es <<'ALPINE'
set -eu
apk add --no-cache openrc nginx nginx-openrc curl jq
printf '\nrc_sys="docker"\n' >> /etc/rc.conf
mkdir -p /run/openrc
printf 'default\n' >/run/openrc/softlevel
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
mpn site add -name cachephp -user cachephp -kind php -php 8.4 -host cachephp.example.test
mpn site apply -name cachephp -apply
printf '%s\n' '<?php echo (int)extension_loaded("redis"), (int)extension_loaded("memcached");' >/home/cachephp/htdocs/index.php
for i in $(seq 1 15); do if curl -fsS -H 'Host: cachephp.example.test' http://127.0.0.1/ | grep -Fxq 11; then break; fi; sleep 1; done
curl -fsS -H 'Host: cachephp.example.test' http://127.0.0.1/ | grep -Fx 11
mpn site extensions -name cachephp -php 8.4 -extension redis=false -extension memcached=false -apply
for i in $(seq 1 15); do if curl -fsS -H 'Host: cachephp.example.test' http://127.0.0.1/ | grep -Fxq 00; then break; fi; sleep 1; done
curl -fsS -H 'Host: cachephp.example.test' http://127.0.0.1/ | grep -Fx 00
php84 -r 'exit(extension_loaded("redis") && extension_loaded("memcached") ? 0 : 1);'
mpn site extensions -name cachephp -php 8.4 -apply
for i in $(seq 1 15); do if curl -fsS -H 'Host: cachephp.example.test' http://127.0.0.1/ | grep -Fxq 11; then break; fi; sleep 1; done
curl -fsS -H 'Host: cachephp.example.test' http://127.0.0.1/ | grep -Fx 11
echo 'PASS: per-site PHP cache module isolation'
ALPINE
