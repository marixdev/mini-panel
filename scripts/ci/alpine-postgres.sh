#!/usr/bin/env bash
set -euo pipefail
docker run --rm --init -i --memory=512m --memory-swap=512m --cpus=1 -e PG_MAJOR \
  -v "$RUNNER_TEMP/pg-lab:/opt/test:ro" alpine:3.25 sh -es <<'ALPINE'
set -eu
apk add --no-cache openrc util-linux jq nginx nginx-openrc shadow runuser curl setpriv mariadb mariadb-client mariadb-openrc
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
cat >/etc/my.cnf.d/zz-ci-memory.cnf <<'MYSQL'
[mariadb]
innodb_buffer_pool_size=32M
aria_pagecache_buffer_size=16M
max_connections=20
bind-address=127.0.0.1
skip-networking=0
MYSQL
rc-service mariadb setup
rc-service mariadb start
install -m 0755 /opt/test/mpn /usr/local/bin/mpn
trap 'cat /var/log/postgresql/postmaster.log 2>/dev/null || true' EXIT
mpn services status -json | jq -e '.[] | select(.key == "postgresql" and .installable == true)'
mpn services install -key=postgresql -series="$PG_MAJOR" -apply
rc-service postgresql status
test -L /etc/runlevels/default/postgresql
test "$(pg_versions get-default)" = "$PG_MAJOR"
runuser -u postgres -- psql -XAt -d postgres -c 'SHOW listen_addresses' | grep -qx localhost
runuser -u postgres -- psql -XAt -d postgres -c 'SHOW password_encryption' | grep -qx scram-sha-256
test "$(runuser -u postgres -- psql -XAt -d postgres -c 'SHOW max_connections')" -le 20
mpn services status -json | jq -e '.[] | select(.key == "postgresql" and .installed == true and .active == true)'
mpn services control -key=postgresql -action=reload -apply
mpn site add -name pgtest -user pgtest -kind static -host pgtest.example.test
mpn site apply -name pgtest -apply
mpn db add -site pgtest -name pgtest -engine postgresql -apply >/tmp/db-created
pw="$(sed -n 's/^  password: //p' /tmp/db-created)"
test -n "$pw"
PGPASSWORD="$pw" psql -h 127.0.0.1 -U pgtest -d pgtest -v ON_ERROR_STOP=1 -c 'CREATE TABLE fixture (v int); INSERT INTO fixture VALUES (7);'
# Database password reset and access isolation.
printf 'Anoth3rTestPass900\n' | mpn db passwd -name pgtest -stdin -apply
PGPASSWORD=Anoth3rTestPass900 psql -h 127.0.0.1 -U pgtest -d pgtest -XAt -c 'SELECT v FROM fixture' | grep -qx 7
if PGPASSWORD="$pw" psql -h 127.0.0.1 -U pgtest -d pgtest -c 'SELECT 1'; then echo "old password accepted"; exit 1; fi
if PGPASSWORD=Anoth3rTestPass900 psql -h 127.0.0.1 -U pgtest -d postgres -c 'CREATE TABLE forbidden (v int)'; then echo "unexpected access"; exit 1; fi
mpn services control -key=postgresql -action=restart -apply
PGPASSWORD=Anoth3rTestPass900 psql -h 127.0.0.1 -U pgtest -d pgtest -XAt -c 'SELECT v FROM fixture' | grep -qx 7
# A mixed MariaDB/PostgreSQL backup on the same site and a real Node web app.
mpn db add -site pgtest -name pgtest_maria -engine mysql -apply >/tmp/maria-created
mariadb pgtest_maria -e 'CREATE TABLE fixture (v int); INSERT INTO fixture VALUES (11);'
printf '%s\n' original | runuser -u pgtest -- tee /home/pgtest/htdocs/recovery.txt >/dev/null
mpn services install -key=node-22 -apply
mpn site add -name nodepg -user nodepg -kind node -host nodepg.example.test -node 22
mpn site apply -name nodepg -apply
cat <<'JS' | runuser -u nodepg -- tee /home/nodepg/htdocs/server.js >/dev/null
require('http').createServer((q,r)=>r.end(process.version)).listen(process.env.SOCKET)
JS
rc-service mpn-app-nodepg restart
for i in $(seq 1 20); do
  if curl -fsS -H 'Host: nodepg.example.test' http://127.0.0.1/ | grep -q '^v22\.'; then break; fi
  sleep 1
done
curl -fsS -H 'Host: nodepg.example.test' http://127.0.0.1/ | grep -q '^v22\.'
mpn backup create -site pgtest -apply
mpn backup verify -site pgtest -backup latest
stamp="$(mpn backup list -site pgtest -json | jq -er 'map(select((.State // .state) == "ok")) | last | (.Backup // .backup)')"
archive="/var/backups/mpn/pgtest/$stamp"
test -s "$archive/pgtest.sql.gz"
test -s "$archive/pgtest_maria.sql.gz"
PGPASSWORD=Anoth3rTestPass900 psql -h 127.0.0.1 -U pgtest -d pgtest -v ON_ERROR_STOP=1 -c 'UPDATE fixture SET v=99;'
mariadb pgtest_maria -e 'UPDATE fixture SET v=99;'
printf '%s\n' modified | runuser -u pgtest -- tee /home/pgtest/htdocs/recovery.txt >/dev/null
# A corrupt PG payload must fail before overwriting any files or either DB.
cp "$archive/pgtest.sql.gz" /tmp/original-pg.sql.gz
printf tampered >> "$archive/pgtest.sql.gz"
if mpn backup restore -site pgtest -backup latest -files -database pgtest -database pgtest_maria -apply; then
  echo "tampered backup accepted" >&2; exit 1
fi
grep -qx modified /home/pgtest/htdocs/recovery.txt
test "$(PGPASSWORD=Anoth3rTestPass900 psql -h 127.0.0.1 -U pgtest -d pgtest -XAt -c 'SELECT v FROM fixture')" = 99
test "$(mariadb -N pgtest_maria -e 'SELECT v FROM fixture')" = 99
cp /tmp/original-pg.sql.gz "$archive/pgtest.sql.gz"
mpn backup restore -site pgtest -backup latest -files -database pgtest -database pgtest_maria -apply
grep -qx original /home/pgtest/htdocs/recovery.txt
test "$(PGPASSWORD=Anoth3rTestPass900 psql -h 127.0.0.1 -U pgtest -d pgtest -XAt -c 'SELECT v FROM fixture')" = 7
test "$(mariadb -N pgtest_maria -e 'SELECT v FROM fixture')" = 11
curl -fsS -H 'Host: nodepg.example.test' http://127.0.0.1/ | grep -q '^v22\.'
mpn site remove -name nodepg -purge -apply
mpn db remove -name pgtest_maria -apply
mpn db remove -name pgtest -apply
test "$(runuser -u postgres -- psql -XAt -d postgres -c "SELECT count(*) FROM pg_database WHERE datname='pgtest'")" = 0
test "$(runuser -u postgres -- psql -XAt -d postgres -c "SELECT count(*) FROM pg_roles WHERE rolname='pgtest'")" = 0
ALPINE
