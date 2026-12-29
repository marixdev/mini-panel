#!/bin/sh
set -eu
if command -v apt-get >/dev/null 2>&1; then
  export DEBIAN_FRONTEND=noninteractive
  apt-get update -qq
  apt-get install -y --no-install-recommends sqlite3 passwd util-linux gzip tar >/dev/null
elif command -v dnf >/dev/null 2>&1; then
  dnf -y install sqlite shadow-utils util-linux gzip tar >/dev/null
else
  echo 'unknown test distribution' >&2
  exit 1
fi
useradd -m -U -c 'mpn site demo' labdemo
useradd -m -U -c 'mpn site other' labother
chmod 711 /home/labdemo /home/labother
install -d -o labdemo -g labdemo -m 0750 /home/labdemo/htdocs
install -d -o labother -g labother -m 0750 /home/labother/htdocs
mpn site add -name demo -kind static -user labdemo -host demo.example.test >/dev/null
mpn site add -name other -kind static -user labother -host other.example.test >/dev/null
mpn sqlite list -site demo
test ! -e /home/labdemo/.mpn-sqlite
mpn sqlite create -site demo -id sample -apply
db=/home/labdemo/.mpn-sqlite/sample.sqlite3
test "$(stat -c '%U:%a' "$db")" = labdemo:600
runuser -u labdemo -- sqlite3 "$db" 'CREATE TABLE items(n INTEGER); INSERT INTO items VALUES(42);'
mpn sqlite browse -site demo -id sample -table items > /tmp/sqlite-preview.json
grep -Fq '"42"' /tmp/sqlite-preview.json
if mpn sqlite browse -site other -id sample -table items; then
  echo 'cross-site database was accepted' >&2; exit 1
fi
if runuser -u labother -- mpn sqlite-worker browse demo labdemo sample </dev/null; then
  echo 'cross-site browser was accepted' >&2; exit 1
fi
if runuser -u labother -- mpn sqlite-worker snapshot demo labdemo sample >/dev/null 2>&1; then
  echo 'cross-site worker was accepted' >&2
  exit 1
fi
if mpn sqlite-worker list demo labdemo '' >/dev/null 2>&1; then
  echo 'root worker was accepted' >&2
  exit 1
fi
mpn backup create -site demo -apply
stamp="$(ls /var/backups/mpn/demo | head -1)"
grep -Fxq sqlite=sample "/var/backups/mpn/demo/$stamp/MANIFEST"
mpn backup verify -site demo -backup "$stamp"
runuser -u labdemo -- sqlite3 "$db" 'INSERT INTO items VALUES(43);'
mpn sqlite restore -site demo -backup "$stamp" -id sample -as recovered -apply
test "$(runuser -u labdemo -- sqlite3 /home/labdemo/.mpn-sqlite/recovered.sqlite3 'SELECT n FROM items;')" = 42
test "$(runuser -u labdemo -- sqlite3 "$db" 'SELECT COUNT(*) FROM items;')" = 2
if mpn sqlite restore -site demo -backup "$stamp" -id sample -as recovered -apply; then
  echo 'overwriting existing SQLite database was accepted' >&2
  exit 1
fi
printf 'tampered' >> "/var/backups/mpn/demo/$stamp/sqlite-sample.sqlite3.gz"
if mpn backup verify -site demo -backup "$stamp"; then
  echo 'tampered archive was accepted' >&2
  exit 1
fi
if mpn sqlite restore -site demo -backup "$stamp" -id sample -as tampered -apply; then
  echo 'tampered restore was accepted' >&2
  exit 1
fi
test ! -e /home/labdemo/.mpn-sqlite/tampered.sqlite3
echo 'SQLITE_PLATFORM_PASS'
