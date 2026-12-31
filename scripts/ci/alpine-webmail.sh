#!/usr/bin/env bash
set -euo pipefail
docker run --rm --init -i --cap-add NET_ADMIN --memory=512m --memory-swap=512m --cpus=1 -v "$RUNNER_TEMP/webmail-lab:/opt/test:ro" alpine:3.25 sh -es <<'ALPINE'
set -eu
apk add --no-cache openrc nginx nginx-openrc curl jq iproute2 nftables
printf '\nrc_sys="docker"\n' >> /etc/rc.conf
mkdir -p /run/openrc /var/lib/mpn
printf 'default\n' >/run/openrc/softlevel
cat >/etc/init.d/container-net <<'SERVICE'
#!/sbin/openrc-run
depend() { provide net; }
start() { ip route >/dev/null; }
SERVICE
chmod +x /etc/init.d/container-net
rc-update add container-net default
rc-service container-net start
MPN_ALPINE_LAB=1 /opt/test/installer.test -test.run '^TestAlpineLabPanelApply$' -test.v -test.timeout=10m
install -m 0755 /opt/test/mpn /usr/local/bin/mpn
mpn firewall enable -apply
mpn mail enable -host mail.example.test -apply
mpn mail domain-add -domain example.test -apply
printf 'FixturePassword123\n' | mpn mail box-add -address ten@example.test -apply
mpn mail webmail -public=false -apply
# Verify local-only listener, actual pinned executable response, and idle activation.
ss -ltn | grep -F '127.0.0.1:8781'
if ss -ltn | grep -E '(0[.]0[.]0[.]0|\*|\[::\]):8781'; then exit 1; fi
sed -i 's/^idle_exit_seconds = .*/idle_exit_seconds = 2/' /var/lib/mpn-mail/config.toml
rc-service mpn-mail restart
for i in $(seq 1 20); do if curl -kfsSL --max-time 5 https://127.0.0.1:2612/ >/tmp/webmail.html; then break; fi; sleep 1; done
grep -Eiq 'login|password|đăng nhập' /tmp/webmail.html
for i in $(seq 1 30); do if ! pidof mpn-mail >/dev/null; then break; fi; sleep 1; done
! pidof mpn-mail >/dev/null
rc-service mpn-mail status
curl -kfsSL --max-time 15 https://127.0.0.1:2612/ | grep -Eiq 'login|password|đăng nhập'
hostip="$(hostname -i | awk '{print $1}')"
if curl -kfsSL --max-time 2 "https://$hostip:2612/"; then exit 1; fi
mpn mail webmail -apply
for i in $(seq 1 20); do
 if curl -kfsSL --max-time 5 "https://$hostip:2612/" >/tmp/public-webmail.html; then break; fi
 sleep 1
done
grep -Eiq 'login|password|đăng nhập' /tmp/public-webmail.html
mpn mail status -json | jq -e '.webmail.public'
nft list table inet mpn | grep -F 'tcp dport 2612 accept'
mpn mail webmail -public=false -apply
mpn mail status -json | jq -e '.webmail.public|not'
if nft list table inet mpn | grep -F 'tcp dport 2612 accept'; then exit 1; fi
if curl -kfsSL --max-time 2 "https://$hostip:2612/"; then exit 1; fi
mpn mail webmail -on=false -apply
if ss -ltn | grep -F '127.0.0.1:8781'; then exit 1; fi
mpn mail disable -apply
echo 'PASS: native OpenRC socket activation and idle exit, public HTTPS firewall and explicit loopback'
ALPINE
