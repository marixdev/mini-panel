#!/bin/sh
set -eu
trap 'cat /var/log/mpn-root.log /var/log/mpn-web.log /tmp/webdav.log 2>/dev/null || true' EXIT
apk add --no-cache openrc jq socat sqlite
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
/opt/test/mpn alpine-preview -cloud-binary /opt/test/mpn-cloud -apply
test -x /usr/local/bin/mpn-cloud
rpc() {
  printf '%s\n' "$1" | su -s /bin/sh -c 'socat -t 120 - UNIX-CONNECT:/run/mpn/root.sock' mpn-web
}
rpc '{"op":"cloud.status"}' | jq -e '.ok and ((.output|fromjson).unavailable != true)'
/opt/test/webdav-fixture >/tmp/webdav.log 2>&1 &
for i in $(seq 1 30); do
  if curl -fsS -u fixture:lab-password -X PROPFIND http://127.0.0.1:18089/ >/dev/null; then break; fi
  sleep 1
done
mpn site add -name preview -kind static -host preview.example.test -user preview
mpn site apply -name preview -apply
printf 'original file contents\n' > /home/preview/htdocs/backup-probe.txt
chown preview: /home/preview/htdocs/backup-probe.txt
mpn sqlite create -site preview -id sample -apply
runuser -u preview -- sqlite3 /home/preview/.mpn-sqlite/sample.sqlite3 'CREATE TABLE items(n); INSERT INTO items VALUES(42);'
mpn backup create -site preview -apply
stamp="$(ls /var/backups/mpn/preview | head -n 1)"
rpc '{"op":"cloud.configure","cloud_storage":{"type":"webdav","values":{"url":"http://127.0.0.1:18089/","user":"fixture","pass":"lab-password","vendor":"other"}}}' | tee /tmp/config-result | jq -e '.ok'
test -x /etc/periodic/daily/mpn-cloud
rpc '{"op":"cloud.enable","site":"preview","cloud_on":true}' | jq -e '.ok'
rpc '{"op":"cloud.sync","site":"preview"}' | jq -e '.ok'
status() { mpn cloud status -site preview -json; }
wait_sync() {
  old="$1"
  want="$2"
  for i in $(seq 1 90); do
    if status | jq -e --argjson old "$old" --argjson want "$want" '.state != null and .state.at > $old and .state.ok == $want' >/dev/null; then
      sleep 1
      return 0
    fi
    sleep 1
  done
  status
  cat /var/log/mpn-root.log /tmp/webdav.log 2>/dev/null || true
  return 1
}
wait_sync 0 true
remote="/tmp/cloud-remote/mpn-backups/preview/$stamp"
test -f "$remote/MANIFEST"
test -f "$remote/sqlite-sample.sqlite3.gz"
base=https://127.0.0.1:2610
pw=LabOnlyPassword123456
printf '%s\n' "$pw" | mpn web passwd -stdin
for i in $(seq 1 30); do
  if curl -kfsS --max-time 3 "$base/login" -o /tmp/login.html; then break; fi
  sleep 1
done
code="$(curl -ksS -c /tmp/cookies -o /tmp/login-result -w '%{http_code}' -H "Origin: $base" --data-urlencode user=admin --data-urlencode "password=$pw" "$base/login")"
echo "login HTTP $code"
test "$code" = 303
grep -q 'mpn' /tmp/cookies
code="$(curl -ksS -b /tmp/cookies -o /tmp/backup-page -w '%{http_code}' "$base/sites/preview/backups")"
echo "backup page HTTP $code"
test "$code" = 200
if ! grep -Fq '/sites/preview/cloud/sync' /tmp/backup-page; then
  grep -E 'Off-site|cloud|alert-error' /tmp/backup-page | cut -c1-500 || true
  status
  exit 1
fi
# Same-size remote corruption must NOT permit deleting the local copy.
cp "$remote/files.tar.gz" /tmp/original-cloud-file
printf X | dd of="$remote/files.tar.gz" bs=1 count=1 conv=notrunc 2>/dev/null
old="$(status | jq -r '.state.at')"
sleep 1
mpn backup local -site preview -n 0 -apply
wait_sync "$old" false
test -f "/var/backups/mpn/preview/$stamp/MANIFEST"
cp /tmp/original-cloud-file "$remote/files.tar.gz"
old="$(status | jq -r '.state.at')"
sleep 1
rpc '{"op":"cloud.sync","site":"preview"}' | jq -e '.ok'
wait_sync "$old" true
test ! -e "/var/backups/mpn/preview/$stamp"
rpc "$(jq -nc --arg stamp "$stamp" '{op:"cloud.fetch",site:"preview",backup:$stamp}')" | jq -e '.ok'
for i in $(seq 1 90); do
  if status | jq -e '.fetch.ok == true and .fetch.running == false' >/dev/null; then break; fi
  sleep 1
done
status | jq -e '.fetch.ok == true and .fetch.running == false'
mpn backup verify -site preview -backup "$stamp"
printf 'changed after backup\n' > /home/preview/htdocs/backup-probe.txt
mpn backup restore -site preview -backup "$stamp" -files -apply
grep -Fx 'original file contents' /home/preview/htdocs/backup-probe.txt
mpn sqlite restore -site preview -backup "$stamp" -id sample -as recovered -apply
test "$(runuser -u preview -- sqlite3 /home/preview/.mpn-sqlite/recovered.sqlite3 'SELECT n FROM items')" = 42
# Newer corrupted remote object must not replace a good older recovery point.
mpn backup local -site preview -n 7 -apply
sleep 1
mpn backup create -site preview -apply
newstamp="$(ls /var/backups/mpn/preview | tail -n 1)"
test "$newstamp" != "$stamp"
old="$(status | jq -r '.state.at')"
rpc '{"op":"cloud.sync","site":"preview"}' | jq -e '.ok'
wait_sync "$old" true
newremote="/tmp/cloud-remote/mpn-backups/preview/$newstamp"
test -f "$newremote/MANIFEST"
cp "$newremote/files.tar.gz" /tmp/new-original
printf X | dd of="$newremote/files.tar.gz" bs=1 count=1 conv=notrunc 2>/dev/null
# Retention without the signing key must fail without deleting copies or inventing a new key.
mv /etc/mpn/backup.key /etc/mpn/backup.key.test
if mpn backup prune -site preview -keep 1 -apply; then
  echo 'retention unexpectedly succeeded with missing signing key' >&2
  exit 1
fi
test ! -e /etc/mpn/backup.key
test -f "/var/backups/mpn/preview/$stamp/MANIFEST"
test -f "/var/backups/mpn/preview/$newstamp/MANIFEST"
mv /etc/mpn/backup.key.test /etc/mpn/backup.key
mpn backup keep -site preview -n 1 -apply
old="$(status | jq -r '.state.at')"
sleep 1
rpc '{"op":"cloud.sync","site":"preview"}' | jq -e '.ok'
wait_sync "$old" false
test -f "$remote/MANIFEST"
cp /tmp/new-original "$newremote/files.tar.gz"
old="$(status | jq -r '.state.at')"
sleep 1
rpc '{"op":"cloud.sync","site":"preview"}' | jq -e '.ok'
wait_sync "$old" true
test ! -e "$remote"
mpn cloud disconnect -apply
test ! -e /etc/periodic/daily/mpn-cloud
echo ALPINE_CLOUD_PASS
