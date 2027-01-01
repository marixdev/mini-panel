#!/usr/bin/env bash
set -euo pipefail
docker run --rm --init -i --memory=512m --memory-swap=512m --cpus=1 \
  -v "$RUNNER_TEMP/panel-lab:/opt/test:ro" alpine:3.25 sh -es <<'ALPINE'
set -eu
apk add --no-cache openrc nginx nginx-openrc curl jq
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
MPN_ALPINE_LAB=1 /opt/test/installer.test -test.run '^TestAlpineLabApply$' -test.v -test.timeout=10m
MPN_ALPINE_LAB=1 /opt/test/installer.test -test.run '^TestAlpineLabPanelApply$' -test.v -test.timeout=10m
trap 'cat /var/log/nginx/error.log /var/log/mpn-web.log 2>/dev/null || true' EXIT
# Match the supported fresh preview installer, which removes the package default.
rm -f /etc/nginx/http.d/default.conf
mpn site add -name public -user public -kind static -host public.example.test
mpn site apply -name public -apply
printf 'public-fixture\n' >/home/public/htdocs/index.html
# Simulate the withdrawn production install marker and upgrade automatically.
test ! -e /etc/nginx/http.d/00-mpn-public-default.conf
printf 'installed\n' >/etc/mpn-alpine-preview
mpn panel migrate -apply
test -f /etc/nginx/http.d/00-mpn-public-default.conf
mpn panel migrate -apply
# The legacy command remains safe and idempotent for repair.
mpn site publish -apply
test -x /etc/periodic/daily/mpn-ssl-renew
rc-service crond status
hostip="$(hostname -i | awk '{print $1}')"
test -n "$hostip"
for i in $(seq 1 20); do
  if curl --noproxy '*' -fsS --max-time 2 -H 'Host: public.example.test' "http://$hostip/" | grep -Fq public-fixture; then break; fi
  sleep 1
done
curl --noproxy '*' -fsS -H 'Host: public.example.test' "http://$hostip/" | grep -Fq public-fixture
curl --noproxy '*' -gfsS -H 'Host: public.example.test' 'http://[::1]/' | grep -Fq public-fixture
if curl --noproxy '*' -fsS --max-time 2 -H 'Host: unknown.example.test' "http://$hostip/"; then exit 1; fi
if curl --noproxy '*' -kfsS --max-time 2 "https://$hostip:2610/"; then exit 1; fi
install -d -m 0755 /var/lib/mpn/acme/.well-known/acme-challenge
printf 'challenge-fixture\n' >/var/lib/mpn/acme/.well-known/acme-challenge/fixture
curl --noproxy '*' -fsS -H 'Host: public.example.test' "http://$hostip/.well-known/acme-challenge/fixture" | grep -Fq challenge-fixture
openssl req -x509 -newkey rsa:2048 -nodes -days 2 -subj /CN=public.example.test -addext subjectAltName=DNS:public.example.test -keyout /tmp/site.key -out /tmp/site.crt
jq -n --rawfile key /tmp/site.key --rawfile cert /tmp/site.crt '{key:$key,cert:$cert,allow_untrusted:true}' | mpn site ssl-custom -name public -apply
install -d -m 0755 /usr/share/mpn/mail-autoconfig
printf '<clientConfig>fixture</clientConfig>\n' >/usr/share/mpn/mail-autoconfig/public.example.test.xml
# Reload is asynchronous. Require all routes, redirects and certificate
# selection to work for three successive rounds, not just one new worker.
check_routes() {
 curl --noproxy '*' -kfsS --max-time 2 --resolve "public.example.test:443:$hostip" https://public.example.test/ | grep -Fq public-fixture || return 1
 curl --noproxy '*' -kfsS --max-time 2 --resolve 'public.example.test:443:[::1]' https://public.example.test/ | grep -Fq public-fixture || return 1
 test "$(curl --noproxy '*' -sS -o /dev/null -w '%{http_code}' -H 'Host: public.example.test' "http://$hostip/")" = 301 || return 1
 curl --noproxy '*' -fsS --max-time 2 -H 'Host: public.example.test' "http://$hostip/.well-known/acme-challenge/fixture" | grep -Fq challenge-fixture || return 1
 curl --noproxy '*' -kfsS --max-time 2 --resolve "public.example.test:443:$hostip" https://public.example.test/.well-known/autoconfig/mail/config-v1.1.xml | grep -Fq '<clientConfig>fixture</clientConfig>' || return 1
 if curl --noproxy '*' -kfsS --max-time 2 --resolve "unknown.example.test:443:$hostip" https://unknown.example.test/; then return 1; fi
 return 0
}
ready=0
for i in $(seq 1 30); do
 if check_routes; then ready=$((ready+1)); else ready=0; fi
 if [ "$ready" = 3 ]; then break; fi
 sleep 1
done
if [ "$ready" != 3 ]; then
 echo "HTTPS/HTTP/Autoconfig routes did not converge after reload" >&2
 set -x
 check_routes || true
 exit 1
fi
mpn site ssl-renew
mpn site ssl-off -name public -apply
echo 'PASS: IPv4/IPv6 websites, unknown host rejection, ACME challenge routing, custom TLS and renewal scheduling'
ALPINE

# A fresh CLI installation publishes the panel and websites by default.
# Run independently of the isolated laboratory installer above.
docker run --rm --init -i --memory=512m --memory-swap=512m --cpus=1 \
  -v "$RUNNER_TEMP/panel-lab:/opt/test:ro" alpine:3.25 sh -es <<'FRESH'
set -eu
apk add --no-cache openrc curl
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
hostip="$(hostname -i | awk '{print $1}')"
test -n "$hostip"
curl --noproxy '*' -kfsS --max-time 10 -o /dev/null "https://$hostip:2610/"
curl --noproxy '*' -gkfsS --max-time 10 -o /dev/null 'https://[::1]:2610/'
test "$(curl --noproxy '*' -ksS -o /dev/null -w '%{http_code}' -H 'Host: attacker.example.test' "https://$hostip:2610/")" = 421
# Do not print the setup token or place it in artifacts.
link="$(mpn web setup-link -quiet)"
token="${link##*?t=}"
test "${#token}" = 43
curl --noproxy '*' -kfsS --max-time 10 -o /dev/null "https://$hostip:2610/setup?t=$token"
unset link token
test -f /etc/nginx/http.d/00-mpn-public-default.conf
test -x /etc/periodic/daily/mpn-ssl-renew
mpn site add -name fresh -user fresh -kind static -host fresh.example.test
mpn site apply -name fresh -apply
printf 'fresh-public-fixture\n' >/home/fresh/htdocs/index.html
for i in $(seq 1 20); do
 if curl --noproxy '*' -fsS --max-time 2 -H 'Host: fresh.example.test' "http://$hostip/" | grep -Fq fresh-public-fixture; then break; fi
 sleep 1
done
curl --noproxy '*' -fsS -H 'Host: fresh.example.test' "http://$hostip/" | grep -Fq fresh-public-fixture
curl --noproxy '*' -gfsS -H 'Host: fresh.example.test' 'http://[::1]/' | grep -Fq fresh-public-fixture
if curl --noproxy '*' -fsS --max-time 2 -H 'Host: unknown.example.test' "http://$hostip/"; then exit 1; fi
test "$(curl --noproxy '*' -ksS -o /dev/null -w '%{http_code}' "https://$hostip:2610/_adminer/")" = 404
grep -Fx 'ListenAddress 127.0.0.1' /etc/ssh/mpn-lab.conf
test -S /run/mpn-web/web.sock
echo 'PASS: fresh Alpine public IPv4/IPv6 HTTPS panel, setup link, strict Host guard, isolated backend and public websites and private SSH defaults'
FRESH
