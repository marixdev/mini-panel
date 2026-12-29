#!/bin/sh
set -eu
trap 'cat /var/log/mpn-root.log /var/log/mpn-web.log /var/log/nginx/error.log 2>/dev/null | tail -n 100 || true' EXIT
apk add --no-cache openrc jq socat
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
/opt/test/mpn alpine-preview -apply
rpc() {
  printf '%s\n' "$1" | su -s /bin/sh -c 'socat -t 120 - UNIX-CONNECT:/run/mpn/root.sock' mpn-web
}
state() { mpn security status -json; }
oom_before="$(awk '$1=="oom_kill" {print $2}' /sys/fs/cgroup/memory.events)"
mpn site add -name preview -kind static -host preview.example.test -user preview
mpn site apply -name preview -apply
printf 'waf probe\n' > /home/preview/htdocs/index.html
chown preview: /home/preview/htdocs/index.html
site=http://127.0.0.1/index.html
query='?q=%3Cscript%3Ealert(1)%3C/script%3E'
code() { curl -sS --max-time 10 -o /dev/null -w '%{http_code}' -H 'Host: preview.example.test' "$site$1"; }
expect() {
  for i in $(seq 1 20); do
    got="$(code "$1")"
    if [ "$got" = "$2" ]; then return 0; fi
    sleep 1
  done
  echo "unexpected HTTP $got (wanted $2)" >&2
  return 1
}
expect "$query" 200
state | jq -e '.waf_mode=="off" and .waf_installed==false'
rpc '{"op":"security.waf","sec_mode":"block"}' | jq -e '.ok==false'
module="$(find /opt/modules -maxdepth 1 -name 'ngx_http_modsecurity_module-*.so')"
install -m 0644 "$module" /tmp/native.so
install -m 0644 /opt/modules/coreruleset-4.25.2.tar.gz /tmp/crs.tgz
sha="$(sha256sum /tmp/native.so | cut -d' ' -f1)"
if mpn security waf-stage -module /tmp/native.so -module-sha256 "$(printf '%064d' 0)" -crs /tmp/crs.tgz -apply; then
  echo 'accepted wrong module checksum' >&2; exit 1
fi
test ! -e /etc/mpn/modsec/native
ln -s /tmp/native.so /tmp/module-link.so
if mpn security waf-stage -module /tmp/module-link.so -module-sha256 "$sha" -crs /tmp/crs.tgz -apply; then
  echo 'accepted symlink module' >&2; exit 1
fi
mpn security waf-stage -module /tmp/native.so -module-sha256 "$sha" -crs /tmp/crs.tgz -apply
state | jq -e '.waf_mode=="off" and .waf_installed==true'
if nginx -T 2>&1 | grep -Fq 'load_module /etc/mpn/modsec/native/'; then
  echo 'module loaded while off' >&2; exit 1
fi
base=https://127.0.0.1:2610
pw=LabOnlyPassword123456
printf '%s\n' "$pw" | mpn web passwd -stdin
for i in $(seq 1 30); do
  if curl -kfsS --max-time 3 "$base/login" -o /tmp/login.html; then break; fi
  sleep 1
done
test "$(curl -ksS -c /tmp/cookies -o /tmp/login-result -w '%{http_code}' -H "Origin: $base" --data-urlencode user=admin --data-urlencode "password=$pw" "$base/login")" = 303
curl -kfsS -b /tmp/cookies "$base/security" -o /tmp/sec
grep -Fq 'action="/security/waf"' /tmp/sec
if grep -Fq 'action="/security/f2b"' /tmp/sec; then echo 'unported controls visible' >&2; exit 1; fi
csrf="$(sed -n 's/.*name="csrf" value="\([^"]*\)".*/\1/p' /tmp/sec | head -n 1)"
test -n "$csrf"
# Failed activation must restore the live off configuration.
setup=/etc/mpn/modsec/native/crs/crs-setup.conf.example
cp "$setup" /tmp/crs-setup-good
printf '\nNotAValidModSecurityDirective Here\n' >> "$setup"
rpc '{"op":"security.waf","sec_mode":"block"}' | jq -e '.ok==false'
state | jq -e '.waf_mode=="off"'
nginx -t
expect "$query" 200
cp /tmp/crs-setup-good "$setup"
rpc '{"op":"security.waf","sec_mode":"detect"}' | jq -e '.ok'
state | jq -e '.waf_mode=="detect"'
expect "$query" 200
# Actual authenticated admin changes mode through the web panel.
test "$(curl -ksS -b /tmp/cookies -H "Origin: $base" --data-urlencode "csrf=$csrf" --data-urlencode mode=block -o /tmp/waf-result -w '%{http_code}' "$base/security/waf")" = 303
state | jq -e '.waf_mode=="block"'
expect '' 200
expect "$query" 403
test "$(curl -ksS -o /dev/null -w '%{http_code}' "$base/login$query")" = 200
rpc '{"op":"security.waf","sec_mode":"off"}' | jq -e '.ok'
state | jq -e '.waf_mode=="off"'
expect "$query" 200
if nginx -T 2>&1 | grep -Fq 'load_module /etc/mpn/modsec/native/'; then exit 1; fi
# Persisted config and exemption survive OpenRC restart.
rc-service nginx restart
expect "$query" 200
curl -kfsS "$base/login" >/dev/null
test "$(awk '$1=="oom_kill" {print $2}' /sys/fs/cgroup/memory.events)" = "$oom_before"
echo "512 MiB cgroup memory peak: $(cat /sys/fs/cgroup/memory.peak) bytes"
cat /sys/fs/cgroup/memory.events
echo ALPINE_WAF_PASS
