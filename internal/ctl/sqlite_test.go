package ctl

import (
	"strings"
	"testing"
)

func TestSQLiteArgvBoundaries(t *testing.T) {
	ok := Request{Op: "db.sqlite.restore", Site: "blog", Backup: "20261104-031500", Name: "db", SQLiteAs: "recovered"}
	if _, err := ok.Argv(); err != nil {
		t.Fatal(err)
	}
	if _, err := (Request{Op: "db.sqlite.browse", Site: "blog", Name: "db", SQLiteTable: `a"b`}).Argv(); err != nil {
		t.Fatal(err)
	}
	for _, r := range []Request{
		{Op: "db.sqlite.browse", Site: "../other", Name: "db"},
		{Op: "db.sqlite.browse", Site: "blog", Name: "../db"},
		{Op: "db.sqlite.browse", Site: "blog", Name: "db", SQLiteTable: "a\x00b"},
		{Op: "db.sqlite.create", Site: "blog", Name: "../other"},
		{Op: "db.sqlite.list", Site: "../other"},
		{Op: "db.sqlite.restore", Site: "blog", Backup: "20261104-031500", Name: "db", SQLiteAs: "db"},
		{Op: "db.sqlite.restore", Site: "blog", Backup: "../bad", Name: "db", SQLiteAs: "new"},
		{Op: "db.sqlite.restore", Site: "blog", Backup: "20261104-031500", Name: "db", SQLiteAs: "/tmp/x"},
	} {
		if _, err := r.Argv(); err == nil {
			t.Errorf("accepted invalid request: %s", r.Op)
		}
	}
}

func TestSQLiteCellEditStdin(t *testing.T) {
	r := Request{Op: "db.sqlite.edit", Site: "blog", Name: "data", SQLiteTable: "items", SQLiteColumn: "text", SQLiteRow: "1", SQLiteKind: "text", SQLiteValue: "secret-value", SQLiteToken: "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"}
	a, err := r.Argv()
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(strings.Join(a, " "), "secret-value") || strings.Contains(r.AuditDetail(), "secret-value") || !strings.Contains(r.Stdin(), "secret-value") {
		t.Fatal("SQLite value leaked or absent from stdin")
	}
	r.SQLiteRow = "1 OR 1=1"
	if _, err := r.Argv(); err == nil {
		t.Fatal("invalid row accepted")
	}
}
