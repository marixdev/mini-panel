#!/usr/bin/env bash
set -euo pipefail
net="mpn-dns-lab-$$"
primary="mpn-dns-primary-$$"
secondary="mpn-dns-secondary-$$"
cleanup() {
 docker logs "$primary" 2>/dev/null | tail -30 || :
 docker logs "$secondary" 2>/dev/null | tail -30 || :
 docker exec "$secondary" sh -c 'tail -60 /var/log/mpn-dns-agent.log 2>/dev/null || true' || :
 docker rm -f "$primary" "$secondary" >/dev/null 2>&1 || :
 docker network rm "$net" >/dev/null 2>&1 || :
}
trap cleanup EXIT
docker network create "$net" >/dev/null
for box in "$primary" "$secondary"; do
 docker run -d --init --name "$box" --network "$net" --memory=256m --memory-swap=256m --cpus=1 -v "$RUNNER_TEMP/agent-lab:/opt/test:ro" alpine:3.25 sleep 10000 >/dev/null
 docker exec -i "$box" sh -es <<'ALPINE'
set -eu
apk add --no-cache openrc jq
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
install -m 0755 /opt/test/mpn /usr/local/bin/mpn
install -m 0755 /opt/test/mpn-dns-agent /usr/local/bin/mpn-dns-agent
ALPINE
done
# Primary has the full memory profile; re-create it with 512 MiB before setup.
docker update --memory=512m --memory-swap=512m "$primary" >/dev/null
ip() { docker inspect -f '{{range .NetworkSettings.Networks}}{{.IPAddress}}{{end}}' "$1"; }
p=$(ip "$primary"); s=$(ip "$secondary")
docker exec "$primary" mpn localdns enable
docker exec "$primary" mpn localdns agent-enroll "$s" "$p" > "$RUNNER_TEMP/enrollment.json"
chmod 0600 "$RUNNER_TEMP/enrollment.json"
printf '{"Action":"create","Zone":{"Name":"example.test","NS":"ns.example.test","SecondaryNS":"ns2.example.test","Secondary":"%s","Records":[{"Name":"ns","Type":"A","Value":"%s","TTL":60},{"Name":"ns2","Type":"A","Value":"%s","TTL":60},{"Name":"@","Type":"A","Value":"192.0.2.50","TTL":60}]}}\n' "$s" "$p" "$s" | docker exec -i "$primary" mpn localdns change
docker exec -i "$secondary" mpn-dns-agent join < "$RUNNER_TEMP/enrollment.json"
docker exec "$secondary" mpn-dns-agent status
docker exec "$secondary" test -L /etc/runlevels/default/mpn-dns-agent
test "$(docker exec "$secondary" stat -c %a /etc/bind/mpn-dns-agent/named.conf)" = 640
wait_answer() {
 for _ in $(seq 1 90); do
  if docker exec "$secondary" dig @127.0.0.1 example.test A +short +time=1 +tries=1 | grep -Fxq "$1"; then return 0; fi
  sleep 1
 done
 docker exec "$secondary" dig @127.0.0.1 example.test A +comments
 return 1
}
wait_answer 192.0.2.50
docker exec "$secondary" dig @127.0.0.1 example.test A +tcp +short | grep -Fx 192.0.2.50
docker exec "$secondary" dig @127.0.0.1 example.org A +recurse +comments | grep -F 'status: REFUSED'
if docker exec "$secondary" dig @127.0.0.1 example.test AXFR +short | grep -Fq 192.0.2.50; then exit 1; fi
serial=$(docker exec "$primary" mpn localdns status example.test | jq -r '.Zones[0].Serial')
printf '{"Action":"add","Zone":{"Name":"example.test"},"Serial":%s,"Record":{"Name":"@","Type":"A","Value":"192.0.2.51","TTL":60}}\n' "$serial" | docker exec -i "$primary" mpn localdns change
wait_answer 192.0.2.51
docker exec "$primary" mpn localdns disable
docker exec "$secondary" mpn-dns-agent stop
if docker exec "$secondary" mpn-dns-agent status; then exit 1; fi
docker exec -i "$secondary" mpn-dns-agent join < "$RUNNER_TEMP/enrollment.json"
wait_answer 192.0.2.51
docker exec "$secondary" mpn-dns-agent stop
rm -f "$RUNNER_TEMP/enrollment.json"
echo 'PASS: Alpine secondary on 256 MiB, real authenticated catalog transfer, update, TCP/UDP, no recursion or open AXFR, stop/rejoin with primary down'
