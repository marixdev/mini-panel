//go:build linux

package sqlitefiles

import (
	"context"
	"strings"
	"testing"

	"mpn/internal/sqlmanager"
)

func TestSQLiteManagerSchemaImportExport(t *testing.T) {
	s, _ := testStore(t)
	ctx := context.Background()
	if e := s.Create(ctx, "advanced"); e != nil {
		t.Fatal(e)
	}
	run := func(command string, q sqlmanager.Query, write bool) any {
		out, e := s.Manager(ctx, "advanced", sqlmanager.Request{Command: command, Params: q}, write)
		if e != nil {
			t.Fatalf("%s: %v", command, e)
		}
		return out
	}
	bad := func(command string, q sqlmanager.Query, write bool) {
		t.Helper()
		if _, e := s.Manager(ctx, "advanced", sqlmanager.Request{Command: command, Params: q}, write); e == nil {
			t.Fatalf("accepted %s %+v", command, q)
		}
	}
	dbKey := func() string {
		return run("ListTables", sqlmanager.Query{}, false).(map[string]any)["schemaKey"].(string)
	}
	get := func(table string) sqlmanager.Page {
		return run("GetTable", sqlmanager.Query{TableName: table, Limit: 20}, false).(sqlmanager.Page)
	}
	key := dbKey()
	bad("CreateTable", sqlmanager.Query{TableName: "bad", SchemaKey: key, Definitions: []sqlmanager.Definition{{Name: "one", Type: "TEXT); DROP TABLE items; --"}}}, true)
	q := sqlmanager.Query{TableName: "items", SchemaKey: key, Definitions: []sqlmanager.Definition{{Name: "id", Type: "INTEGER", Primary: true}, {Name: "name", Type: "TEXT", Unique: true}, {Name: "n", Type: "INTEGER"}, {Name: "b", Type: "BLOB"}, {Name: "r", Type: "REAL"}, {Name: "note", Type: "TEXT", Default: &sqlmanager.Change{Kind: "text", Text: "' default"}}}}
	bad("CreateTable", q, false)
	run("CreateTable", q, true)
	bad("CreateTable", q, true)
	p := get("items")
	if !p.TableInfo.CanAlter || p.TableInfo.SchemaKey == "" || len(p.TableInfo.Columns) != 6 {
		t.Fatal("schema metadata missing")
	}
	row := []sqlmanager.Change{{Column: "id", Kind: "integer", Text: "1"}, {Column: "name", Kind: "text", Text: "item"}, {Column: "n", Kind: "integer", Text: "9007199254740993"}, {Column: "b", Kind: "blob", Text: "00FF"}, {Column: "r", Kind: "real", Text: "1.2345678901234567"}}
	run("InsertRows", sqlmanager.Query{TableName: "items", SchemaKey: p.TableInfo.SchemaKey, Records: [][]sqlmanager.Change{row}}, true)
	p = get("items")
	bad("InsertRows", sqlmanager.Query{TableName: "items", SchemaKey: p.TableInfo.SchemaKey, Records: [][]sqlmanager.Change{{{Column: "id", Kind: "integer", Text: "2"}, {Column: "name", Kind: "text", Text: "new"}}, {{Column: "id", Kind: "integer", Text: "3"}, {Column: "name", Kind: "text", Text: "item"}}}}, true)
	if get("items").TableInfo.Count != 1 {
		t.Fatal("partial failed import")
	}
	out := run("ExportRows", sqlmanager.Query{TableName: "items", Limit: 20}, false).(sqlmanager.Export)
	if out.Format != "mpn-sqlite-v1" || len(out.Rows) != 1 || out.HasMore {
		t.Fatalf("export %+v", out)
	}
	values := map[string]sqlmanager.Change{}
	for _, c := range out.Rows[0] {
		values[c.Column] = c
	}
	if values["n"].Text != "9007199254740993" || !strings.EqualFold(values["b"].Text, "00ff") || values["note"].Text != "' default" {
		t.Fatalf("not lossless: %+v", values)
	}
	old := get("items").TableInfo.SchemaKey
	run("RenameTable", sqlmanager.Query{TableName: "items", SchemaKey: old, NewName: "renamed"}, true)
	bad("AddColumn", sqlmanager.Query{TableName: "renamed", SchemaKey: old, Definitions: []sqlmanager.Definition{{Name: "x", Type: "TEXT"}}}, true)
	run("AddColumn", sqlmanager.Query{TableName: "renamed", SchemaKey: get("renamed").TableInfo.SchemaKey, Definitions: []sqlmanager.Definition{{Name: "extra", Type: "TEXT"}}}, true)
	run("RenameColumn", sqlmanager.Query{TableName: "renamed", SchemaKey: get("renamed").TableInfo.SchemaKey, ColumnName: "extra", NewName: "other"}, true)
	bad("DropColumn", sqlmanager.Query{TableName: "renamed", SchemaKey: get("renamed").TableInfo.SchemaKey, ColumnName: "other", Confirm: "wrong"}, true)
	run("DropColumn", sqlmanager.Query{TableName: "renamed", SchemaKey: get("renamed").TableInfo.SchemaKey, ColumnName: "other", Confirm: "other"}, true)
	// Re-import the lossless export into another table with the same definitions.
	q.TableName = "restored"
	q.SchemaKey = dbKey()
	run("CreateTable", q, true)
	run("InsertRows", sqlmanager.Query{TableName: "restored", SchemaKey: get("restored").TableInfo.SchemaKey, Records: out.Rows}, true)
	round := run("ExportRows", sqlmanager.Query{TableName: "restored", Limit: 20}, false).(sqlmanager.Export)
	for _, c := range round.Rows[0] {
		if c.Kind != values[c.Column].Kind || c.Text != values[c.Column].Text {
			t.Fatalf("roundtrip %+v vs %+v", c, values[c.Column])
		}
	}
	bad("DropTable", sqlmanager.Query{TableName: "restored", SchemaKey: get("restored").TableInfo.SchemaKey, Confirm: "renamed"}, true)
	run("DropTable", sqlmanager.Query{TableName: "restored", SchemaKey: get("restored").TableInfo.SchemaKey, Confirm: "restored"}, true)
	if names := run("ListTables", sqlmanager.Query{}, false).(map[string]any)["tables"].([]string); len(names) != 1 || names[0] != "renamed" {
		t.Fatal(names)
	}
}
