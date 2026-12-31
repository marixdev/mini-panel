#!/bin/sh
set -eu
if command -v apt-get >/dev/null 2>&1; then
  export DEBIAN_FRONTEND=noninteractive
  apt-get update -qq
  apt-get install -y --no-install-recommends jq passwd util-linux gzip tar >/dev/null
elif command -v dnf >/dev/null 2>&1; then
  dnf -y install jq shadow-utils util-linux gzip tar >/dev/null
elif command -v apk >/dev/null 2>&1; then
  apk add --no-cache jq shadow util-linux gzip tar >/dev/null
else
  exit 1
fi
# Do not preinstall the SQLite package: exercise Panel's own service plan.
if ! test -x /usr/bin/sqlite3; then mpn services install -key sqlite -apply; fi
/usr/bin/sqlite3 --version
mpn services status -json | jq -e 'any(.[]; .key=="sqlite" and .installed==true)' >/dev/null
if mpn services control -key sqlite -action start >/dev/null 2>&1; then echo 'unexpected SQLite daemon'; exit 1; fi
useradd -m -U -c 'mpn site demo' labdemo
useradd -m -U -c 'mpn site other' labother
chmod 711 /home/labdemo /home/labother
install -d -o labdemo -g labdemo -m 0750 /home/labdemo/htdocs
install -d -o labother -g labother -m 0750 /home/labother/htdocs
mpn site add -name demo -kind static -user labdemo -host demo.example.test >/dev/null
mpn site add -name other -kind static -user labother -host other.example.test >/dev/null
mpn sqlite create -site demo -id sample -apply
db=/home/labdemo/.mpn-sqlite/sample.sqlite3
test "$(stat -c '%U:%a' "$db")" = labdemo:600
read_manager(){ mpn sqlite manager-read -site demo -id sample; }
write_manager(){ mpn sqlite manager-write -site demo -id sample -apply; }
get_table(){ jq -nc --arg t "$1" '{Command:"GetTable",Params:{TableName:$t,Limit:20}}' | read_manager; }
schema_key(){ get_table "$1" | jq -er '.tableInfo.schemaKey'; }
dbkey="$(printf '%s' '{"Command":"ListTables","Params":{}}' | read_manager | jq -er '.schemaKey')"
jq -nc --arg k "$dbkey" '{Command:"CreateTable",Params:{TableName:"items",SchemaKey:$k,Definitions:[{Name:"id",Type:"INTEGER",Primary:true},{Name:"n",Type:"INTEGER"},{Name:"value",Type:"TEXT"},{Name:"bin",Type:"BLOB"}]}}' | write_manager | jq -e '.status=="ok"' >/dev/null
key="$(schema_key items)"
jq -nc --arg k "$key" '{Command:"InsertRows",Params:{TableName:"items",SchemaKey:$k,Records:[[{column:"id",kind:"integer",text:"1"},{column:"n",kind:"integer",text:"9007199254740993"},{column:"value",kind:"text",text:"hello"},{column:"bin",kind:"blob",text:"00ff"}]]}}' | write_manager | jq -e '.rowsAffected==1' >/dev/null
get_table items | jq -e '.rows[0].values.n.text=="9007199254740993"' >/dev/null
printf '%s' '{"Command":"ExportRows","Params":{"TableName":"items","Limit":20}}' | read_manager > /tmp/sqlite-export.json
jq -e '.format=="mpn-sqlite-v1" and (.rows|length==1) and (.rows[0]|any(.column=="bin" and .kind=="blob" and (.text|ascii_downcase)=="00ff"))' /tmp/sqlite-export.json >/dev/null
dbkey="$(printf '%s' '{"Command":"ListTables","Params":{}}' | read_manager | jq -er '.schemaKey')"
jq -nc --arg k "$dbkey" '{Command:"CreateTable",Params:{TableName:"restored",SchemaKey:$k,Definitions:[{Name:"id",Type:"INTEGER",Primary:true},{Name:"n",Type:"INTEGER"},{Name:"value",Type:"TEXT"},{Name:"bin",Type:"BLOB"}]}}' | write_manager | jq -e '.status=="ok"' >/dev/null
key="$(schema_key restored)"
jq -c --arg k "$key" '{Command:"InsertRows",Params:{TableName:"restored",SchemaKey:$k,Records:.rows}}' /tmp/sqlite-export.json | write_manager | jq -e '.rowsAffected==1' >/dev/null
key="$(schema_key restored)"
jq -nc --arg k "$key" '{Command:"AddColumn",Params:{TableName:"restored",SchemaKey:$k,Definitions:[{Name:"extra",Type:"TEXT"}]}}' | write_manager | jq -e '.status=="ok"' >/dev/null
key="$(schema_key restored)"
jq -nc --arg k "$key" '{Command:"RenameColumn",Params:{TableName:"restored",SchemaKey:$k,ColumnName:"extra",NewName:"renamed"}}' | write_manager | jq -e '.status=="ok"' >/dev/null
key="$(schema_key restored)"
jq -nc --arg k "$key" '{Command:"DropColumn",Params:{TableName:"restored",SchemaKey:$k,ColumnName:"renamed",Confirm:"renamed"}}' | write_manager | jq -e '.status=="ok"' >/dev/null
key="$(schema_key restored)"
jq -nc --arg k "$key" '{Command:"RenameTable",Params:{TableName:"restored",SchemaKey:$k,NewName:"renamed"}}' | write_manager | jq -e '.status=="ok"' >/dev/null
key="$(schema_key renamed)"
jq -nc --arg k "$key" '{Command:"DropTable",Params:{TableName:"renamed",SchemaKey:$k,Confirm:"renamed"}}' | write_manager | jq -e '.status=="ok"' >/dev/null
if printf '%s' '{"Command":"ListTables","Params":{}}' | mpn sqlite manager-read -site other -id sample >/dev/null 2>&1; then echo 'cross-site database accepted'; exit 1; fi
mpn sqlite remove -site demo -id sample -apply
test ! -e "$db"
echo SQLITE_MANAGER_PLATFORM_PASS
