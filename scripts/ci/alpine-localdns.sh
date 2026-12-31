#!/usr/bin/env bash
set -euo pipefail
docker run --rm --memory=256m --memory-swap=256m -v "$RUNNER_TEMP/dns-lab:/opt/test:ro" alpine:3.25 sh -ec 'if /opt/test/mpn localdns enable; then exit 1; fi'
docker run --rm --init -i --cap-add NET_ADMIN --memory=512m --memory-swap=512m --cpus=1 -v "$RUNNER_TEMP/dns-lab:/opt/test:ro" alpine:3.25 sh -es <<'ALPINE'
set -eu
apk add --no-cache openrc jq nftables iproute2 openssh
printf '\nrc_sys="docker"\n' >> /etc/rc.conf
mkdir -p /run/openrc /run/sshd /var/lib/mpn /etc/mpn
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
ssh-keygen -A
mpn firewall enable -apply
mpn localdns enable
nft list table inet mpn | grep -F "tcp dport 53 accept"
nft list table inet mpn | grep -F "udp dport 53 accept"
mpn localdns status | jq -e '.Enabled and .Running'
printf '%s\n' '{"Action":"create","Zone":{"Name":"example.test","NS":"ns.example.test","Records":[{"Name":"ns","Type":"A","Value":"192.0.2.30","TTL":60},{"Name":"@","Type":"A","Value":"192.0.2.50","TTL":60},{"Name":"@","Type":"AAAA","Value":"2001:db8::50","TTL":60}]}}' | mpn localdns change
hostip="$(hostname -i | awk '{print $1}')"
dig @"$hostip" example.test A +short | grep -Fx 192.0.2.50
dig @::1 example.test AAAA +short | grep -Fx 2001:db8::50
dig @"$hostip" example.test A +tcp +short | grep -Fx 192.0.2.50
dig @127.0.0.1 example.org A +recurse +comments | grep -F 'status: REFUSED'
if dig @127.0.0.1 example.test AXFR +short | grep -Fq 192.0.2.50; then exit 1; fi
mpn localdns agent-enroll 192.0.2.60 192.0.2.50 >/tmp/enrollment
test "$(jq -r .Secret /tmp/enrollment)" != null
test "$(stat -c %a /etc/bind/mpn/current/state.json)" = 600
test "$(stat -c %a /etc/bind/mpn/current/named.conf)" = 640
mpn localdns agent-revoke 192.0.2.60
mpn localdns disable
if nft list table inet mpn | grep -E "(tcp|udp) dport 53 accept"; then exit 1; fi
mpn localdns status | jq -e '(.Enabled|not) and (.Running|not)'
mpn localdns enable
dig @127.0.0.1 example.test A +short | grep -Fx 192.0.2.50
mpn localdns disable
echo 'PASS: native authoritative DNS IPv4/IPv6 TCP/UDP, recursion and transfer restrictions, catalog enrollment, persistence and OpenRC lifecycle'
ALPINE
