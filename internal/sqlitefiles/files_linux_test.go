//go:build linux

package sqlitefiles

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"testing"
)

func testStore(t *testing.T) (*Store, string) {
	t.Helper()
	if os.Geteuid() == 0 {
		t.Skip("requires an ordinary website UID")
	}
	home := t.TempDir()
	s, err := openHome(home)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })
	return s, home
}

func TestCreateAndExportCommittedWAL(t *testing.T) {
	s, home := testStore(t)
	ctx := context.Background()
	if err := s.Create(ctx, "blog"); err != nil {
		t.Fatal(err)
	}
	if err := s.Create(ctx, "blog"); err == nil {
		t.Fatal("overwrote database")
	}
	db, err := sql.Open("sqlite", dsn(s.path("blog.sqlite3"), "rw"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var mode string
	if err := db.QueryRow("PRAGMA journal_mode=WAL").Scan(&mode); err != nil || mode != "wal" {
		t.Fatalf("WAL unavailable: %s %v", mode, err)
	}
	if _, err := db.Exec("CREATE TABLE example(value INTEGER); INSERT INTO example VALUES(42)"); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(home, directory, "blog.sqlite3-wal")); err != nil {
		t.Fatal("expected live WAL:", err)
	}
	name, err := s.Snapshot(ctx, "blog")
	if err != nil {
		t.Fatal(err)
	}
	b, err := sql.Open("sqlite", dsn(s.path(name), "ro"))
	if err != nil {
		t.Fatal(err)
	}
	defer b.Close()
	var got int
	if err := b.QueryRow("SELECT value FROM example").Scan(&got); err != nil || got != 42 {
		t.Fatalf("snapshot lost WAL data: %d %v", got, err)
	}
	if _, err := db.Exec("INSERT INTO example VALUES(43)"); err != nil {
		t.Fatal(err)
	}
	var count int
	if err := b.QueryRow("SELECT COUNT(*) FROM example").Scan(&count); err != nil || count != 1 {
		t.Fatalf("snapshot changed after backup: %d %v", count, err)
	}
}

func TestRejectLinksAndUnexpectedPaths(t *testing.T) {
	s, home := testStore(t)
	ctx := context.Background()
	private := filepath.Join(home, directory)
	if err := os.Symlink("/etc/passwd", filepath.Join(private, "bad.sqlite3")); err != nil {
		t.Fatal(err)
	}
	if err := s.Create(ctx, "bad"); err == nil {
		t.Fatal("symlink replaced")
	}
	if _, err := s.Snapshot(ctx, "bad"); err == nil {
		t.Fatal("symlink opened")
	}
	for _, bad := range []string{"../other", "a/b", "x.sqlite3", "..", "UPPER", "a;ATTACH"} {
		if err := s.Create(ctx, bad); err == nil {
			t.Fatalf("invalid ID %q accepted", bad)
		}
		if _, err := s.Snapshot(ctx, bad); err == nil {
			t.Fatalf("invalid ID %q accepted", bad)
		}
	}
	if err := s.Create(ctx, "ok"); err != nil {
		t.Fatal(err)
	}
	if err := os.Link(filepath.Join(private, "ok.sqlite3"), filepath.Join(private, "hard.sqlite3")); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Snapshot(ctx, "ok"); err == nil {
		t.Fatal("hardlinked file opened")
	}
	other := t.TempDir()
	if err := os.Symlink(private, filepath.Join(other, directory)); err != nil {
		t.Fatal(err)
	}
	if st, err := openHome(other); err == nil {
		st.Close()
		t.Fatal("symlink database directory opened")
	}
}
