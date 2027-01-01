#!/usr/bin/env bash
set -euo pipefail
docker run --rm --init -i --memory="${TEST_RAM}m" --memory-swap="${TEST_RAM}m" --cpus=1 -e UNINSTALL_MODE -e TEST_RAM \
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
trap 'cat /root/mpn-uninstall.log /var/log/mpn-root.log 2>/dev/null || true' EXIT
/opt/test/mpn alpine-preview -apply
mpn site add -name remove -user remove -kind static -host remove.example.test
mpn site apply -name remove -apply
printf 'uninstall-fixture\n' >/home/remove/htdocs/index.html
useradd -m outsider
printf 'keep\n' >/home/outsider/keep
test -f /etc/ssh/sshd_config
cp /etc/ssh/sshd_config /tmp/sshd.original
mpn uninstall -mode "$UNINSTALL_MODE"
test -x /usr/local/bin/mpn
if mpn uninstall -mode all -confirm wrong-host -apply; then exit 1; fi
test -f /home/remove/htdocs/index.html
if [ "$UNINSTALL_MODE" = backup ]; then
  if ! test -x /usr/bin/sqlite3; then mpn services install -key sqlite -apply; fi
  if [ "$TEST_RAM" != 256 ]; then
    mpn sqlite create -site remove -id fixture -apply
    sqlite3 /home/remove/.mpn-sqlite/fixture.sqlite3 "CREATE TABLE items(value TEXT); INSERT INTO items VALUES('preserved');"
  fi
  # Force a failed backup and check that the website and panel survive.
  test ! -e /var/backups/mpn || mv /var/backups/mpn /var/backups/mpn.test
  mkdir -p /var/backups
  touch /var/backups/mpn
  if mpn uninstall -mode backup -confirm "$(hostname)" -apply; then exit 1; fi
  rm /var/backups/mpn
  if [ -d /var/backups/mpn.test ]; then mv /var/backups/mpn.test /var/backups/mpn; fi
  test -f /home/remove/htdocs/index.html
  test -x /usr/local/bin/mpn
fi
# The web account sends the same RPC as the authenticated global-admin page.
req="$(jq -nc --arg mode "$UNINSTALL_MODE" --arg host "$(hostname)" '{op:"panel.uninstall",uninstall_mode:$mode,hostname:$host}')"
printf '%s\n' "$req" | su -s /bin/sh -c 'socat -t 120 - UNIX-CONNECT:/run/mpn/root.sock' mpn-web | tee /tmp/result | jq -e '.ok'
for i in $(seq 1 120); do
  if [ ! -e /usr/local/bin/mpn ] && grep -q 'Mini Panel was removed' /root/mpn-uninstall.log; then break; fi
  sleep 1
done
grep -q 'Mini Panel was removed' /root/mpn-uninstall.log
test ! -e /usr/local/bin/mpn
test ! -e /etc/mpn
test ! -e /etc/mpn-alpine-preview
test ! -e /home/remove
test -f /home/outsider/keep
cmp /tmp/sshd.original /etc/ssh/sshd_config
apk info -e openssh
! apk info -e nginx
if [ "$UNINSTALL_MODE" = backup ]; then
  find /root/mpn-backups-* -name MANIFEST | grep -q /remove/
  test -s /root/mpn-backups-*/backup.key
  archive="$(find /root/mpn-backups-* -name files.tar.gz | head -n1)"
  test -n "$archive"
  tar -tzf "$archive" | grep -q index.html
  if [ "$TEST_RAM" != 256 ]; then
  sqlitearchive="$(find /root/mpn-backups-* -name '*fixture*' | head -n1)"
  test -n "$sqlitearchive"
  gzip -dc "$sqlitearchive" >/tmp/restored.sqlite3
  # APK removed SQLite CLI, reinstall in disposable test container solely for verification.
  apk add --no-cache sqlite
  test "$(sqlite3 /tmp/restored.sqlite3 'SELECT value FROM items')" = preserved
  fi
fi
ALPINE
