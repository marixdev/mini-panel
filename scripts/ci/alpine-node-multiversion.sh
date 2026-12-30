#!/usr/bin/env bash
set -euo pipefail
docker run --rm --init -i --memory=512m --memory-swap=512m --cpus=1 \
  -v "$RUNNER_TEMP/node-lab:/opt/test:ro" alpine:3.25 sh -es <<'ALPINE'
set -eu
apk add --no-cache openrc nginx nginx-openrc curl jq shadow runuser setpriv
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
trap 'cat /var/log/mpn-app-*.log 2>/dev/null || true' EXIT
mpn services status -json | jq -e '[.[] | select((.key | startswith("node-")) and .installable)] | length == 5'
for major in 18 20 22 24 26; do
  mpn services install -key="node-$major" -apply
  "/opt/node/$major/bin/node" --version | grep -Eq "^v$major\\."
  PATH="/opt/node/$major/bin:$PATH" "/opt/node/$major/bin/npm" --version
done
test ! -e /usr/bin/node
mpn services status -json | jq -e '[.[] | select((.key | startswith("node-")) and .installed and .removable)] | length == 5'
create_node_site() {
  name=$1; major=$2
  mpn site add -name "$name" -user "$name" -kind node -host "$name.example.test" -node "$major"
  mpn site apply -name "$name" -apply
  cat <<'JS' | runuser -u "$name" -- tee "/home/$name/htdocs/server.js" >/dev/null
require('http').createServer((q,r)=>r.end(process.version+' '+process.execPath)).listen(process.env.SOCKET)
JS
  rc-service "mpn-app-$name" restart
}
assert_version() {
  name=$1; major=$2
  for i in $(seq 1 20); do
    result="$(curl -fsS -H "Host: $name.example.test" http://127.0.0.1/ 2>/dev/null || true)"
    case "$result" in v"$major".*" /opt/node/"*) return 0;; esac
    sleep 1
  done
  echo "unexpected response from $name for Node $major: $result" >&2
  exit 1
}
create_node_site legacy 18
create_node_site modern 26
assert_version legacy 18
assert_version modern 26
if mpn services remove -key=node-18 -apply; then echo "removed a runtime still used by a website"; exit 1; fi
mpn site set -name legacy -node 20 -apply
assert_version legacy 20
assert_version modern 26
mpn services remove -key=node-18 -apply
test ! -e /opt/node/18
for major in 20 22 24 26; do test -x "/opt/node/$major/bin/node"; done
mpn site set -name legacy -node 22 -apply
assert_version legacy 22
mpn site set -name legacy -node 24 -apply
assert_version legacy 24
assert_version modern 26
mpn site remove -name legacy -purge -apply
mpn site remove -name modern -purge -apply
# Compatibility for an old RC site or server with APK-managed Node.js already present.
apk add --no-cache nodejs
mpn services remove -key=node-26 -apply
test ! -e /opt/node/26
test -x /usr/bin/node
mpn services status -json | jq -e '.[] | select(.key == "node-26" and .installed and (.removable|not))'
mpn services install -key=python -apply
python3 --version | grep '^Python 3\.14\.'
python3 -m pip --version
echo 'PASS: all five versions, simultaneous sites, version changes, protected removal and native fallback'
ALPINE
