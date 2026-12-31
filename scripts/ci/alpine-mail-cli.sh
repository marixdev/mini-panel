#!/usr/bin/env bash
set -euo pipefail
docker run --rm --memory=256m --memory-swap=256m -v "$RUNNER_TEMP/mail-lab:/opt/test:ro" alpine:3.25 sh -ec 'mkdir -p /var/lib/mpn; if /opt/test/mpn mail enable -host mail.example.test -apply; then exit 1; fi; test ! -e /etc/mpn/mail/.alpine-managed'
docker run --rm --init -i --cpus=1 --memory=512m --memory-swap=512m -v "$RUNNER_TEMP/mail-lab:/opt/test:ro" alpine:3.25 sh -es <<'ALPINE'
set -eu
apk add --no-cache openrc jq curl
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
install -m 0755 /opt/test/mpn /usr/local/bin/mpn
mpn mail enable -host mail.example.test -apply
mpn mail status -json | jq -e '.on and .services.postfix and .services.dovecot and .services.opendkim'
mpn mail domain-add -domain example.test -apply
printf 'FixturePassword123\n' | mpn mail box-add -address ten@example.test -apply
mpn mail alias-set -address info@example.test -targets ten@example.test -apply
doveadm auth test ten@example.test FixturePassword123
mpn mail box-quota -address ten@example.test -quota 20 -apply
printf 'FixturePassword456\n' | mpn mail box-passwd -address ten@example.test -apply
doveadm auth test ten@example.test FixturePassword456
mpn mail status -json | jq -e '.on and (.mailboxes|length)==1'
mpn mail disable -apply
mpn mail status -json | jq -e '(.on|not) and (.services.postfix|not) and (.services.dovecot|not)'
mpn mail enable -apply
doveadm auth test ten@example.test FixturePassword456
mpn mail disable -apply
echo 'PASS: Alpine mail CLI, 256 guard, 512 MiB lifecycle, state and password updates'
ALPINE
