#!/usr/bin/env bash
set -euo pipefail
# NET_ADMIN is scoped to this disposable container network namespace.
docker run --rm --init -i --cap-add NET_ADMIN --memory=512m --memory-swap=512m --cpus=1 \
 -v "$RUNNER_TEMP/fw-lab:/opt/test:ro" alpine:3.25 sh -es <<'ALPINE'
set -eu
apk add --no-cache openrc nftables iproute2 openssh jq
printf '\nrc_sys="docker"\n' >> /etc/rc.conf
mkdir -p /run/openrc /var/lib/mpn /etc/mpn /run/sshd
printf 'default\n' >/run/openrc/softlevel
install -m 0755 /opt/test/mpn /usr/local/bin/mpn
ssh-keygen -A
nft add table inet foreign
nft 'add chain inet foreign input { type filter hook input priority 0; policy accept; }'
if mpn firewall enable -apply; then echo 'foreign firewall not rejected'; exit 1; fi
nft list table inet foreign
nft delete chain inet foreign input
mpn firewall enable -apply
mpn firewall status -json | jq -e '.on and .active and (.locked.panel|length==0)'
mkdir -p /etc/nginx/http.d
printf "listen 0.0.0.0:2610 ssl;\nlisten [::]:2610 ssl;\n" >/etc/nginx/http.d/01-mpn-panel-lab.conf
printf "listen 2611 ssl;\nlisten [::]:2611 ssl;\n" >/etc/nginx/http.d/02-mpn-pma.conf
printf "listen 127.0.0.1:2613 ssl;\n" >/etc/nginx/http.d/04-mpn-adminer.conf
mpn firewall load
mpn firewall status -json | jq -e '(.locked.panel | sort) == [2610,2611]'
nft list table inet mpn | grep -E 'tcp dport .*2610.*2611.*accept'
nft list table inet foreign
mpn firewall add -action allow -proto tcp -port 8080 -apply
nft list table inet mpn | grep -F 'tcp dport 8080 accept'
mpn firewall load
rc-update show default | grep -F mpn-firewall
mpn firewall disable -apply
if nft list table inet mpn; then exit 1; fi
nft list table inet foreign
mpn firewall status -json | jq -e '(.on|not) and (.active|not)'
echo 'PASS: real nftables enable, reload, disable, foreign input guard and only public panel/browser ports'
ALPINE
