//go:build linux

package sqlitefiles

import (
	"context"
	"database/sql"
	"testing"

	"mpn/internal/sqlmanager"
)

func TestSQLiteManagerRealDatabase(t *testing.T) {
	s, _ := testStore(t)
	ctx := context.Background()
	if e := s.Create(ctx, "db"); e != nil {
		t.Fatal(e)
	}
	db, e := sql.Open("sqlite", dsn(s.path("db.sqlite3"), "rw"))
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	_, e = db.Exec(`CREATE TABLE items(id INTEGER PRIMARY KEY, txt TEXT, n INTEGER); INSERT INTO items VALUES(1,'before',9007199254740993),(2,'other',42); CREATE TABLE noid(n TEXT PRIMARY KEY) WITHOUT ROWID; INSERT INTO noid VALUES('x'); CREATE TABLE binary(b BLOB); INSERT INTO binary VALUES(zeroblob(8));`)
	if e != nil {
		t.Fatal(e)
	}
	get := func(q sqlmanager.Query) sqlmanager.Page {
		out, e := s.Manager(ctx, "db", sqlmanager.Request{Command: "GetTable", Params: q}, false)
		if e != nil {
			t.Fatal(e)
		}
		return out.(sqlmanager.Page)
	}
	page := get(sqlmanager.Query{TableName: "items", Limit: 1})
	if len(page.Rows) != 1 || !page.HasMore || page.TableInfo.Count != 2 || page.Rows[0].Key == nil || page.Rows[0].Values["n"].Text != "9007199254740993" {
		t.Fatalf("bad page: %+v", page)
	}
	key := *page.Rows[0].Key
	if page.Rows[0].Values["id"].Editable {
		t.Fatal("primary key editable")
	}
	edit := sqlmanager.Request{Command: "UpdateRow", Params: sqlmanager.Query{TableName: "items", Key: key, Changes: []sqlmanager.Change{{Column: "txt", Kind: "text", Text: "'; DROP TABLE items; --"}}}}
	if _, e := s.Manager(ctx, "db", edit, false); e == nil {
		t.Fatal("write via read operation")
	}
	if _, e := s.Manager(ctx, "db", edit, true); e != nil {
		t.Fatal(e)
	}
	if _, e := s.Manager(ctx, "db", edit, true); e == nil {
		t.Fatal("stale edit allowed")
	}
	filtered := get(sqlmanager.Query{TableName: "items", Limit: 20, Condition: sqlmanager.Condition{Cases: []sqlmanager.Filter{{Column: "txt", Operator: "eq", Value: "other"}}}})
	if len(filtered.Rows) != 1 || filtered.Rows[0].Values["txt"].Text != "other" {
		t.Fatal("filter failed")
	}
	now := get(sqlmanager.Query{TableName: "items", Limit: 20})
	del := sqlmanager.Request{Command: "DeleteRows", Params: sqlmanager.Query{TableName: "items", Keys: []string{*now.Rows[0].Key, key}}}
	if _, e := s.Manager(ctx, "db", del, true); e == nil {
		t.Fatal("stale deletion allowed")
	}
	if got := get(sqlmanager.Query{TableName: "items", Limit: 20}); len(got.Rows) != 2 {
		t.Fatal("partial deletion")
	}
	del.Params.Keys = []string{*now.Rows[0].Key, *now.Rows[1].Key}
	if _, e := s.Manager(ctx, "db", del, true); e != nil {
		t.Fatal(e)
	}
	if got := get(sqlmanager.Query{TableName: "items", Limit: 20}); len(got.Rows) != 0 {
		t.Fatal("delete failed")
	}
	if get(sqlmanager.Query{TableName: "noid", Limit: 20}).Rows[0].Key != nil || get(sqlmanager.Query{TableName: "binary", Limit: 20}).Rows[0].Key != nil {
		t.Fatal("unsafe row writable")
	}
	if _, e := s.Manager(ctx, "db", sqlmanager.Request{Command: "GetTable", Params: sqlmanager.Query{TableName: "sqlite_schema", Limit: 20}}, false); e == nil {
		t.Fatal("system table allowed")
	}
}
