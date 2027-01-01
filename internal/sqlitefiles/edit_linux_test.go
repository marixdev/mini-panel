//go:build linux

package sqlitefiles

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"testing"
)

func TestSQLiteCellEditAndRemove(t *testing.T) {
	s, home := testStore(t)
	ctx := context.Background()
	if err := s.Create(ctx, "db"); err != nil {
		t.Fatal(err)
	}
	db, err := sql.Open("sqlite", dsn(s.path("db.sqlite3"), "rw"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.Exec(`CREATE TABLE items(n INTEGER, txt TEXT, b BLOB); INSERT INTO items VALUES(42,'old',zeroblob(2)); CREATE TABLE noid(n TEXT PRIMARY KEY) WITHOUT ROWID; INSERT INTO noid VALUES('x')`); err != nil {
		t.Fatal(err)
	}
	preview, err := s.Browse(ctx, "db", "items")
	if err != nil || len(preview.RowIDs) != 1 || preview.RowIDs[0] != "1" {
		t.Fatalf("preview: %+v %v", preview, err)
	}
	in := CellRequest{Table: "items", Row: "1", Column: "txt", Kind: "text", Value: "' ; DROP TABLE items; --"}
	cell, err := s.Cell(ctx, "db", in)
	if err != nil || !cell.Editable || cell.Value != "old" {
		t.Fatalf("cell: %+v %v", cell, err)
	}
	in.Token = cell.Token
	if err := s.EditCell(ctx, "db", in); err != nil {
		t.Fatal(err)
	}
	if err := s.EditCell(ctx, "db", in); err == nil {
		t.Fatal("stale cell token accepted")
	}
	var got string
	if err := db.QueryRow("SELECT txt FROM items").Scan(&got); err != nil || got != in.Value {
		t.Fatalf("value=%q err=%v", got, err)
	}
	for _, bad := range []CellRequest{{Table: "items", Row: "1", Column: "b"}, {Table: "noid", Row: "1", Column: "n"}, {Table: "items", Row: "1", Column: "bad"}, {Table: "sqlite_schema", Row: "1", Column: "sql"}} {
		if c, err := s.Cell(ctx, "db", bad); err == nil && c.Editable {
			t.Fatalf("unsafe cell accepted: %+v", bad)
		}
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(home, directory)
	if err := os.WriteFile(filepath.Join(dir, "db.sqlite3-wal"), []byte("active"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := s.Remove("db"); err == nil {
		t.Fatal("removed active WAL database")
	}
	if err := os.Remove(filepath.Join(dir, "db.sqlite3-wal")); err != nil {
		t.Fatal(err)
	}
	if err := s.Remove("db"); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, "db.sqlite3")); !os.IsNotExist(err) {
		t.Fatalf("database remains: %v", err)
	}
	if err := s.Remove("../db"); err == nil {
		t.Fatal("invalid ID")
	}
}
