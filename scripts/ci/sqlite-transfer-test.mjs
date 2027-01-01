import assert from "node:assert/strict";
import fs from "node:fs";
import vm from "node:vm";
// Exercise the exact browser parser without exposing a runtime global.
const js=fs.readFileSync(new URL("../../internal/web/assets/sqliteadmin/manager.js",import.meta.url),"utf8");
const marker='  const root = document.getElementById("mpn-sqliteadmin");';
assert(js.includes(marker));
const ctx={TextEncoder};
vm.runInNewContext(js.replace(marker,"  globalThis.transfer=transfer; return;"),ctx);
const {parse,serialize}=ctx.transfer;
const names=["id","phrase",'odd"name',"n","b","empty","null","numericText"],table='odd"table';
const rows=[[{column:"id",kind:"integer",text:"9007199254740993"},{column:"phrase",kind:"text",text:"O'Brien, \"quotes\"\r\nXin chào; DROP TABLE t;"},{column:'odd"name',kind:"real",text:"1.25e-3"},{column:"n",kind:"integer",text:"-9223372036854775808"},{column:"b",kind:"blob",text:"00ff"},{column:"empty",kind:"text",text:""},{column:"null",kind:"null",text:""},{column:"numericText",kind:"text",text:"0012"}]];
const data={format:"mpn-sqlite-v1",table,columns:names.map(name=>({name})),rows,offset:0,nextOffset:1,hasMore:false};
const plain=v=>JSON.parse(JSON.stringify(v));
for(const format of ["json","csv","sql"]){
 const content=serialize(format,data,table);
 assert.deepEqual(plain(parse(format,content,table,names)),rows,format);
}
assert.deepEqual(plain(parse("csv","a,b\r\n,\r\n\"\",\"a\r\nb\"\r\n","t",["a","b"])),[
 [{column:"a",kind:"null",text:""},{column:"b",kind:"null",text:""}],
 [{column:"a",kind:"text",text:""},{column:"b",kind:"text",text:"a\r\nb"}]
]);
assert.deepEqual(plain(parse("csv","\uFEFFa\r\n\"0012\"\r\n","t",["a"])),[[{column:"a",kind:"text",text:"0012"}]]);
assert.deepEqual(plain(parse("sql","-- comment\nINSERT INTO [t] (a,b) VALUES ('a''b',X''),('x',NULL); /* end */","t",["a","b"])),[
 [{column:"a",kind:"text",text:"a'b"},{column:"b",kind:"blob",text:""}],
 [{column:"a",kind:"text",text:"x"},{column:"b",kind:"null",text:""}]
]);
for(const source of [
 "INSERT INTO t(a) VALUES('ok'); DROP TABLE t;",
 "INSERT INTO other(a) VALUES('x');","INSERT INTO main.t(a) VALUES('x');",
 "INSERT INTO t(a) VALUES(load_extension('x'));","ATTACH DATABASE 'x' AS y;",
 "CREATE TABLE t(a);","INSERT OR REPLACE INTO t(a) VALUES(1);",
 "INSERT INTO t(a) SELECT 1;","INSERT INTO t(a) VALUES(1) ON CONFLICT DO NOTHING;",
 "INSERT INTO t(a,a) VALUES(1,2);","INSERT INTO t(z) VALUES(1);",
 "INSERT INTO t(a) VALUES(X' 00');","INSERT INTO t(a) VALUES(9223372036854775808);",
 "INSERT INTO t(a) VALUES('unterminated);","INSERT INTO t(a) VALUES(1); /* open",
 "INSERT INTO t(a) VALUES(1e999);","INSERT INTO t(a) VALUES(0);".repeat(101)
])assert.throws(()=>parse("sql",source,"t",["a"]),source.slice(0,90));
for(const source of ["a,a\n1,2","x\n1","a\n1,2","a\n\"unclosed","a\n\"x\"bad","a\n"+("a\n".repeat(101)),"a\n"+("x".repeat(4097))])assert.throws(()=>parse("csv",source,"t",["a"]));
assert.throws(()=>parse("json",JSON.stringify({format:"mpn-sqlite-v1",rows:[[{column:"a",kind:"text",text:"x"},{column:"a",kind:"text",text:"y"}]]}),"t",["a"]));
assert.throws(()=>parse("csv","a\n"+"x".repeat(65536),"t",["a"]));
assert.equal(serialize("csv",{...data,rows:[]} ,table).split("\r\n").length,2);
assert.equal(serialize("sql",{...data,rows:[]},table),"");
console.log("PASS CSV/SQL/JSON typed round trip, quoted values, strict SQL grammar, malformed files, limits");
