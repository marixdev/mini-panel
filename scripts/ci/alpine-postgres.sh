#!/usr/bin/env bash
set -euo pipefail
docker run --rm --init -i --memory=512m --memory-swap=512m --cpus=1 -e PG_MAJOR \
  -v "$RUNNER_TEMP/pg-lab:/opt/test:ro" alpine:3.25 sh -es <<'ALPINE'
set -eu
apk add --no-cache openrc util-linux jq nginx nginx-openrc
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
mpn db remove -name pgtest -apply
test "$(runuser -u postgres -- psql -XAt -d postgres -c "SELECT count(*) FROM pg_database WHERE datname='pgtest'")" = 0
test "$(runuser -u postgres -- psql -XAt -d postgres -c "SELECT count(*) FROM pg_roles WHERE rolname='pgtest'")" = 0
ALPINE
