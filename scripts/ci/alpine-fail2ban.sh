#!/usr/bin/env bash
set -euo pipefail
docker run --rm --memory=256m --memory-swap=256m -v "$RUNNER_TEMP/f2b-lab:/opt/test:ro" alpine:3.25 sh -ec 'mkdir -p /var/lib/mpn; if /opt/test/mpn security f2b -apply; then exit 1; fi'
docker run --rm --init -i --cap-add NET_ADMIN --memory=512m --memory-swap=512m --cpus=1 -v "$RUNNER_TEMP/f2b-lab:/opt/test:ro" alpine:3.25 sh -es <<'ALPINE'
set -eu
apk add --no-cache openrc nftables iproute2 openssh jq
printf '\nrc_sys="docker"\n' >> /etc/rc.conf
mkdir -p /run/openrc /var/lib/mpn /etc/mpn /run/sshd
printf 'default\n' >/run/openrc/softlevel
install -m 0755 /opt/test/mpn /usr/local/bin/mpn
ssh-keygen -A
install -m 0644 -o root -g root /dev/null /var/log/mpn-web.log
mpn security f2b -apply
mpn security status -json | jq -e '.f2b_active and .f2b_on'
for i in $(seq 1 6); do printf '%s login failed from 192.0.2.69\n' "$(date '+%Y/%m/%d %H:%M:%S')" >> /var/log/mpn-web.log; done
for i in $(seq 1 30); do
 if fail2ban-client status mpn-panel | grep -Fq 192.0.2.69 && nft list table inet mpn-f2b 2>/dev/null | grep -Fq 192.0.2.69; then break; fi
 sleep 1
done
fail2ban-client status mpn-panel | grep -F 192.0.2.69
nft list table inet mpn-f2b | grep -F 192.0.2.69
mpn firewall enable -apply
nft list table inet mpn
mpn security unban -jail mpn-panel -ip 192.0.2.69 -apply
mpn security f2b -on=false -apply
nft list table inet mpn
mpn firewall disable -apply
echo 'PASS: 256 MiB guard, managed log ban/unban, native firewall coexistence and service lifecycle'
ALPINE
