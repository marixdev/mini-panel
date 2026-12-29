package ctl

import "testing"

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
