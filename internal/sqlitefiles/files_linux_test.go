//go:build linux

package sqlitefiles

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"os"
	"path/filepath"
	"reflect"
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

type brokenWriter struct{}

func (brokenWriter) Write([]byte) (int, error) { return 0, errors.New("consumer failed") }

func TestStreamAndRestoreNew(t *testing.T) {
	s, home := testStore(t)
	ctx := context.Background()
	if err := s.Create(ctx, "source"); err != nil {
		t.Fatal(err)
	}
	db, err := sql.Open("sqlite", dsn(s.path("source.sqlite3"), "rw"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.Exec("PRAGMA journal_mode=WAL; CREATE TABLE items(n INTEGER); INSERT INTO items VALUES(42)"); err != nil {
		t.Fatal(err)
	}
	var image bytes.Buffer
	if err := s.SnapshotTo(ctx, "source", &image); err != nil {
		t.Fatal(err)
	}
	if err := s.SnapshotTo(ctx, "source", brokenWriter{}); err == nil {
		t.Fatal("ignored consumer error")
	}
	if err := s.RestoreNew(ctx, "copy", bytes.NewReader(image.Bytes()), 1<<20); err != nil {
		t.Fatal(err)
	}
	if err := s.RestoreNew(ctx, "copy", bytes.NewReader(image.Bytes()), 1<<20); err == nil {
		t.Fatal("overwrote existing database")
	}
	if err := s.RestoreNew(ctx, "bad", bytes.NewReader(image.Bytes()), 100); err == nil {
		t.Fatal("accepted oversized image")
	}
	if err := s.RestoreNew(ctx, "bad", bytes.NewReader(make([]byte, 4096)), 1<<20); err == nil {
		t.Fatal("accepted invalid image")
	}
	copyDB, err := sql.Open("sqlite", dsn(s.path("copy.sqlite3"), "ro"))
	if err != nil {
		t.Fatal(err)
	}
	defer copyDB.Close()
	var n int
	if err := copyDB.QueryRow("SELECT n FROM items").Scan(&n); err != nil || n != 42 {
		t.Fatalf("restored data = %d, err = %v", n, err)
	}
	ids, err := s.List()
	if err != nil || !reflect.DeepEqual(ids, []string{"copy", "source"}) {
		t.Fatalf("IDs = %v, err = %v", ids, err)
	}
	entries, err := os.ReadDir(filepath.Join(home, directory))
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if filepath.Ext(e.Name()) == ".sqlite3" && e.Name() != "source.sqlite3" && e.Name() != "copy.sqlite3" {
			t.Fatalf("left temporary image %s", e.Name())
		}
	}
	if err := os.Symlink("source.sqlite3", filepath.Join(home, directory, "unsafe.sqlite3")); err != nil {
		t.Fatal(err)
	}
	if _, err := s.List(); err == nil {
		t.Fatal("silently ignored an unsafe database")
	}
}

func TestBrowseReadOnlyAndBounded(t *testing.T) {
	s, home := testStore(t)
	ctx := context.Background()
	if err := s.Create(ctx, "blog"); err != nil {
		t.Fatal(err)
	}
	db, err := sql.Open("sqlite", dsn(s.path("blog.sqlite3"), "rw"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.Exec(`PRAGMA journal_mode=WAL; CREATE TABLE "a""b"(n INTEGER, content BLOB, txt TEXT); INSERT INTO "a""b" VALUES(42, zeroblob(4096), '<script>'); CREATE VIEW hidden AS SELECT * FROM "a""b"`); err != nil {
		t.Fatal(err)
	}
	got, err := s.Browse(ctx, "blog", `a"b`)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got.Tables, []string{`a"b`}) || len(got.Rows) != 1 || got.Rows[0][0] != "42" || len(got.Rows[0][1]) != 66 || got.Rows[0][2] != "<script>" {
		t.Fatalf("unexpected result: %#v", got)
	}
	for _, name := range []string{"hidden", "sqlite_schema", "a;ATTACH DATABASE", "not-there"} {
		if _, err := s.Browse(ctx, "blog", name); err == nil {
			t.Fatalf("accepted %q", name)
		}
	}
	if err := os.Symlink("blog.sqlite3", filepath.Join(home, directory, "bad.sqlite3")); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Browse(ctx, "bad", ""); err == nil {
		t.Fatal("opened symlink")
	}
	if _, err := s.Browse(ctx, "../blog", ""); err == nil {
		t.Fatal("opened path")
	}
	var n int
	if err := db.QueryRow(`SELECT count(*) FROM "a""b"`).Scan(&n); err != nil || n != 1 {
		t.Fatalf("source changed: %v %d", err, n)
	}
}
