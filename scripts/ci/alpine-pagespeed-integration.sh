#!/usr/bin/env bash
set -euo pipefail
docker run --rm --init -i --memory="${TEST_RAM}m" --memory-swap="${TEST_RAM}m" --cpus=1 -e TEST_RAM \
  -v "$RUNNER_TEMP/panel-lab:/opt/test:ro" alpine:3.25 sh -es <<'ALPINE'
set -eu
apk add --no-cache openrc curl socat jq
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
trap 'cat /var/log/nginx/error.log /var/log/mpn-web.log 2>/dev/null || true' EXIT
/opt/test/mpn alpine-preview -apply
mpn site add -name speed -user speed -kind static -host speed.example.test
mpn site apply -name speed -apply
printf '<html><head></head><body>\n <p>hello</p>\n<!-- a comment -->\n</body></html>\n' >/home/speed/htdocs/index.html
module=/usr/lib/nginx/modules/mpn-ngx_pagespeed_module.so
test ! -e "$module"
if [ "$TEST_RAM" = 256 ]; then
  if mpn site speed -name speed -on=true -apply >/tmp/refusal 2>&1; then exit 1; fi
  grep -q "minimum resource profile" /tmp/refusal
  test ! -e "$module"
  exit 0
fi
mpn site speed -name speed -on=true -apply
test -f "$module"
nginx -t
hostip="$(hostname -i | awk '{print $1}')"
for i in $(seq 1 30); do
  curl --noproxy '*' -fsS -D /tmp/h -H 'Host: speed.example.test' "http://$hostip/" -o /tmp/body || true
  if grep -iq '^X-Page-Speed:' /tmp/h && grep -q hello /tmp/body && ! grep -q 'a comment' /tmp/body; then break; fi
  sleep 1
done
grep -iq '^X-Page-Speed:' /tmp/h
grep -q hello /tmp/body
! grep -q 'a comment' /tmp/body
mpn site speed -name speed -on=false -apply
nginx -t
for i in $(seq 1 30); do
  curl --noproxy '*' -fsS -D /tmp/h -H 'Host: speed.example.test' "http://$hostip/" -o /tmp/body || true
  if ! grep -iq '^X-Page-Speed:' /tmp/h && grep -q 'a comment' /tmp/body; then break; fi
  sleep 1
done
! grep -iq '^X-Page-Speed:' /tmp/h
grep -q 'a comment' /tmp/body
if apk info -e gcompat; then exit 1; fi
ALPINE
