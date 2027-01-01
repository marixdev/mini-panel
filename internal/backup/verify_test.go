package backup

import (
	"compress/gzip"
	"os"
	"path/filepath"
	"testing"
)

func writeGzip(t *testing.T, path, data string) {
	t.Helper()
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	z := gzip.NewWriter(f)
	if _, err := z.Write([]byte(data)); err != nil {
		t.Fatal(err)
	}
	if err := z.Close(); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
}

func TestVerifyLocalBeforeRestore(t *testing.T) {
	dir := t.TempDir()
	stamp := "20261104-031500"
	key := []byte("01234567890123456789012345678901")
	m := Manifest{Site: "demo", Stamp: stamp, Files: true, DBs: []string{"demo"}}
	files, db := filepath.Join(dir, "files.tar.gz"), filepath.Join(dir, "demo.sql.gz")
	writeGzip(t, files, "files")
	writeGzip(t, db, "database")
	if err := Seal(dir, m, key); err != nil {
		t.Fatal(err)
	}
	if _, err := VerifyLocal(dir, "demo", stamp, true, m.DBs, key, false); err != nil {
		t.Fatal(err)
	}
	writeGzip(t, db, "changed")
	if _, err := VerifyLocal(dir, "demo", stamp, true, m.DBs, key, false); err == nil {
		t.Fatal("accepted tampered database")
	}
	if _, err := VerifyLocal(dir, "demo", stamp, true, []string{"demo_extra"}, key, false); err == nil {
		t.Fatal("accepted absent database")
	}
	if _, err := VerifyLocal(dir, "demo", "20261105-031500", true, nil, key, false); err == nil {
		t.Fatal("accepted copied manifest")
	}
	if err := os.Remove(files); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(db, files); err != nil {
		t.Fatal(err)
	}
	if _, err := VerifyLocal(dir, "demo", stamp, true, nil, key, false); err == nil {
		t.Fatal("accepted symlink")
	}
	if err := os.Remove(files); err != nil {
		t.Fatal(err)
	}
	writeGzip(t, files, "files")
	if err := os.WriteFile(filepath.Join(dir, "MANIFEST"), []byte(m.String()), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := VerifyLocal(dir, "demo", stamp, true, m.DBs, key, false); err == nil {
		t.Fatal("accepted unsigned without explicit consent")
	}
	if _, err := VerifyLocal(dir, "demo", stamp, true, m.DBs, key, true); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "MANIFEST"), []byte(m.Sign([]byte("wrong key"))), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := VerifyLocal(dir, "demo", stamp, true, m.DBs, key, true); err == nil {
		t.Fatal("accepted bad MAC in legacy mode")
	}
}

func TestSQLitePayloadAuthenticated(t *testing.T) {
	dir := t.TempDir()
	key := []byte("01234567890123456789012345678901")
	m := Manifest{Site: "demo", Stamp: "20261104-031500", Files: true, SQLiteIDs: []string{"blog"}}
	writeGzip(t, filepath.Join(dir, "files.tar.gz"), "files")
	p := filepath.Join(dir, SQLiteFile("blog"))
	writeGzip(t, p, "SQLite snapshot")
	if err := Seal(dir, m, key); err != nil {
		t.Fatal(err)
	}
	got, err := VerifyLocal(dir, m.Site, m.Stamp, false, nil, key, false)
	if err != nil || len(got.SQLiteIDs) != 1 || got.SQLiteIDs[0] != "blog" {
		t.Fatalf("SQLite manifest: %v %v", got, err)
	}
	writeGzip(t, p, "tampered")
	if _, err := VerifyLocal(dir, m.Site, m.Stamp, true, nil, key, false); err == nil {
		t.Fatal("selective restore ignored tampered SQLite payload")
	}
	m.SQLiteIDs = []string{"../bad"}
	if err := Seal(dir, m, key); err == nil {
		t.Fatal("accepted invalid SQLite ID")
	}
}
