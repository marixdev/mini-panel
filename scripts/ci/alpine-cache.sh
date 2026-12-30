#!/usr/bin/env bash
set -euo pipefail
docker run --rm --init -i --memory=512m --memory-swap=512m --cpus=1 \
  -v "$RUNNER_TEMP/cache-lab:/opt/test:ro" alpine:3.25 sh -es <<'ALPINE'
set -eu
apk add --no-cache openrc jq nginx nginx-openrc shadow runuser curl setpriv socat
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
for kind in redis memcached; do
  mpn services status -json | jq -e --arg k "$kind" '.[] | select(.key == $k and .installable)'
  mpn services install -key "$kind" -apply
done
for name in cachea cacheb; do
  mpn site add -name "$name" -user "$name" -kind static -host "$name.example.test"
  mpn site apply -name "$name" -apply
done
for kind in redis memcached; do
  mpn site cache -name cachea -kind "$kind" -memory 32 -apply
  sock="/run/mpn-$kind/cachea/$kind.sock"
  test -S "$sock"
  test "$(stat -c %a "/run/mpn-$kind/cachea")" = 700
  mpn site cache -name cachea -json | jq -e --arg k "$kind" '.[] | select(.kind == $k and .on and .state == "active" and .memory_mb == 32)'
  if [ "$kind" = redis ]; then
    printf 'PING\r\n' | runuser -u cachea -- socat -T2 - "UNIX-CONNECT:$sock" | grep -F '+PONG'
  else
    printf 'version\r\n' | runuser -u cachea -- socat -T2 - "UNIX-CONNECT:$sock" | grep -F VERSION
  fi
  if runuser -u cacheb -- socat -T1 /dev/null "UNIX-CONNECT:$sock"; then echo 'cross-site socket accessible'; exit 1; fi
  if mpn services remove -key "$kind" -apply; then echo 'removed cache in use'; exit 1; fi
  rc-service "mpn-$kind-cachea" restart
  test -L "/etc/runlevels/default/mpn-$kind-cachea"
done
# Neither cache exposes its standard TCP port.
if socat -T1 /dev/null TCP:127.0.0.1:6379 || socat -T1 /dev/null TCP:127.0.0.1:11211; then exit 1; fi
mpn site cache -name cachea -kind redis -off -apply
test ! -e /etc/init.d/mpn-redis-cachea
mpn site remove -name cachea -purge -apply
test ! -e /etc/init.d/mpn-memcached-cachea
for kind in redis memcached; do
  mpn services remove -key "$kind" -apply
done
# Verify native PHP PostgreSQL extensions actually load.
mpn services install -key php-8.4 -apply
php84 -r 'exit(extension_loaded("pgsql") && in_array("pgsql", PDO::getAvailableDrivers()) ? 0 : 1);'
ALPINE
docker run --rm --memory=256m --memory-swap=256m -v "$RUNNER_TEMP/cache-lab:/opt/test:ro" alpine:3.25 sh -ec '
if /opt/test/mpn services install -key redis -apply; then echo "cache unexpectedly available on 256 MiB"; exit 1; fi
'
