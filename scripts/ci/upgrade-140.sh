#!/usr/bin/env bash
# Metadata migration only: never uses the host's production database or applies services.
set -euo pipefail
d="${1:?temporary fixture directory}"
release="${2:-v1.4.0}"
case "$release" in v1.4.0|v1.4.1) ;; *) exit 2;; esac
printf 'UPGRADE_FROM=%s\n' "$release"
old="$d/mpn-old"
new="$d/mpn-new"
db="$d/site-fixture.db"
test -x "$old" && test -x "$new" && test ! -e "$db"
"$old" site add -db "$db" -kind static -name static-lab -user staticlab -host static.test -host www.static.test
"$old" site add -db "$db" -kind php -name php-lab -user phplab -php 8.4 -host php.test
"$old" site add -db "$db" -kind proxy -name proxy-lab -user proxylab -host proxy.test -upstream http://127.0.0.1:8000
"$old" site add -db "$db" -kind node -name node-lab -user nodelab -host node.test -node 22 -entry server.js -port 32100
python3 - "$db" <<'PY'
import sqlite3,sys
db=sqlite3.connect(sys.argv[1])
db.execute("PRAGMA foreign_keys=ON")
sid=db.execute("SELECT id FROM sites WHERE name='php-lab'").fetchone()[0]
db.execute("UPDATE sites SET php_ini=?,tls=1,ssl_mode='custom',allow_http=1 WHERE id=?", ('{"memory_limit":"128M"}',sid))
db.execute("INSERT INTO databases(name,site_id,created_at) VALUES(?,?,?)",('lab_db',sid,1700000000))
db.execute("INSERT INTO cron_jobs(site_id,schedule,command,created_at) VALUES(?,?,?,?)",(sid,'0 4 * * *','echo upgrade-test',1700000000))
db.execute("INSERT INTO settings(key,value) VALUES(?,?)",('bg.percent','25'))
db.commit()
assert db.execute("PRAGMA integrity_check").fetchone()[0]=="ok"
assert not db.execute("PRAGMA foreign_key_check").fetchall()
print("OLD_SCHEMA",db.execute("PRAGMA user_version").fetchone()[0])
PY
# Snapshot the actual prior DB, including all its populated rows.
python3 - "$db" "$d/old-copy.db" <<'PY'
import sqlite3,sys
with sqlite3.connect(sys.argv[1]) as source,sqlite3.connect(sys.argv[2]) as dest:
    source.backup(dest)
PY
"$new" site list -db "$db" -json
# Compare old columns and values in every old table, including foreign-key rows.
python3 - "$d/old-copy.db" "$db" <<'PY'
import sqlite3,sys
old,new=[sqlite3.connect(p) for p in sys.argv[1:]]
oldver=old.execute("PRAGMA user_version").fetchone()[0]
newver=new.execute("PRAGMA user_version").fetchone()[0]
assert newver>=oldver,(oldver,newver)
assert new.execute("PRAGMA integrity_check").fetchone()[0]=="ok"
assert not new.execute("PRAGMA foreign_key_check").fetchall()
def ident(s): return '"' + s.replace('"','""') + '"'
for (name,) in old.execute("SELECT name FROM sqlite_master WHERE type='table' AND name NOT LIKE 'sqlite_%'"):
    cols=[row[1] for row in old.execute("PRAGMA table_info("+ident(name)+")")]
    query="SELECT "+", ".join(map(ident,cols))+" FROM "+ident(name)
    a=sorted(map(repr,old.execute(query).fetchall()))
    b=sorted(map(repr,new.execute(query).fetchall()))
    assert a==b, (name,len(a),len(b))
    if a: print("PRESERVED",name,len(a))
print("SCHEMA",oldver,"->",newver)
PY
# Opening again must not attempt to replay a migration.
"$new" site list -db "$db" -json >/dev/null
python3 - "$db" <<'PY'
import sqlite3,sys
with sqlite3.connect(sys.argv[1]) as db:
    assert db.execute("PRAGMA integrity_check").fetchone()[0]=="ok"
    assert not db.execute("PRAGMA foreign_key_check").fetchall()
    assert db.execute("SELECT count(*) FROM sites").fetchone()[0]==4
print("UPGRADE_METADATA_PASS")
PY
# Verify the pre-upgrade snapshot can be restored into a separate database
# and opened by the exact released binary, not by the newer binary.
python3 - "$d/old-copy.db" "$d/restored.db" <<'PY'
import sqlite3,sys
with sqlite3.connect(sys.argv[1]) as source,sqlite3.connect(sys.argv[2]) as dest:
    source.backup(dest)
PY
"$old" site list -db "$d/restored.db" -json >/dev/null
python3 - "$d/old-copy.db" "$d/restored.db" <<'PY'
import sqlite3,sys
with sqlite3.connect(sys.argv[1]) as old, sqlite3.connect(sys.argv[2]) as restored:
    assert old.execute("PRAGMA user_version").fetchone()==restored.execute("PRAGMA user_version").fetchone()
    assert restored.execute("PRAGMA integrity_check").fetchone()[0]=="ok"
    assert not restored.execute("PRAGMA foreign_key_check").fetchall()
    def ident(s): return '"' + s.replace('"','""') + '"'
    for (name,) in old.execute("SELECT name FROM sqlite_master WHERE type='table' AND name NOT LIKE 'sqlite_%'"):
        query="SELECT * FROM "+ident(name)
        assert sorted(map(repr,old.execute(query).fetchall()))==sorted(map(repr,restored.execute(query).fetchall())),name
print("BACKUP_RESTORE_OLD_BINARY_PASS")
PY
printf 'UPGRADE_AND_RESTORE_PASS %s\n' "$release"
