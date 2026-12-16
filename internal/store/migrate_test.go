package store

import (
	"database/sql"
	"path/filepath"
	"testing"
)

// A database created by the first release (schema version 1, no tls column) must upgrade without losing sites.
func TestUpgradeFromVersion1(t *testing.T) {
	path := filepath.Join(t.TempDir(), "old.db")
	raw, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	for _, q := range []string{
		schemaV1, "PRAGMA user_version = 1",
		`INSERT INTO sites (name, kind, system_user, root_dir, php_version, created_at) VALUES ('old','php','old','/home/old/htdocs','8.4',1)`,
		`INSERT INTO hostnames (hostname, site_id, position) VALUES ('old.example.com', 1, 0)`,
	} {
		if _, err := raw.Exec(q); err != nil {
			t.Fatalf("%s: %v", q, err)
		}
	}
	raw.Close()

	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	got, err := s.GetSite("old")
	if err != nil || got.TLS || len(got.Hostnames) != 1 || got.PHPVersion != "8.4" {
		t.Fatalf("site after upgrade: %+v err=%v", got, err)
	}
	if err := s.SetTLS("old", true); err != nil {
		t.Fatal(err)
	}
	if got, _ := s.GetSite("old"); !got.TLS {
		t.Error("TLS flag was not saved")
	}
	var v int
	if err := s.db.QueryRow("PRAGMA user_version").Scan(&v); err != nil || v != schemaVersion {
		t.Errorf("user_version=%d err=%v", v, err)
	}
	if err := s.SetTLS("missing", true); err == nil {
		t.Error("unknown site must be an error")
	}
}

// Preview builds could add the engine column without advancing the release schema version.
func TestUpgradeWithExistingDatabaseEngine(t *testing.T) {
	for _, tc := range []struct {
		name, definition string
		compatible       bool
	}{
		{"preview", "TEXT NOT NULL DEFAULT 'mysql'", true},
		{"incompatible", "TEXT", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "preview.db")
			raw, err := sql.Open("sqlite", path)
			if err != nil {
				t.Fatal(err)
			}
			defer raw.Close()
			raw.SetMaxOpenConns(1)
			old := &Store{raw}
			for i := 0; i < 18; i++ {
				if err := old.runMigration(i); err != nil {
					t.Fatalf("prepare migration %d: %v", i+1, err)
				}
			}
			if _, err := raw.Exec("ALTER TABLE databases ADD COLUMN engine " + tc.definition); err != nil {
				t.Fatal(err)
			}
			if _, err := raw.Exec(`INSERT INTO sites (name, kind, system_user, root_dir, created_at) VALUES ('old', 'static', 'old', '/home/old/htdocs', 1)`); err != nil {
				t.Fatal(err)
			}
			if tc.compatible {
				if _, err := raw.Exec(`INSERT INTO databases (name, site_id, created_at, engine) VALUES ('old_db', 1, 1, 'postgresql')`); err != nil {
					t.Fatal(err)
				}
			}
			upgraded, err := Open(path)
			if !tc.compatible {
				if err == nil {
					upgraded.Close()
					t.Fatal("expected incompatible schema to be rejected")
				}
				var v int
				if err := raw.QueryRow("PRAGMA user_version").Scan(&v); err != nil || v != 18 {
					t.Fatalf("failed migration changed user_version to %d: %v", v, err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			defer upgraded.Close()
			var v int
			if err := upgraded.db.QueryRow("PRAGMA user_version").Scan(&v); err != nil || v != schemaVersion {
				t.Fatalf("user_version=%d err=%v", v, err)
			}
			if _, err := upgraded.GetSite("old"); err != nil {
				t.Fatal(err)
			}
			var engine string
			if err := upgraded.db.QueryRow("SELECT engine FROM databases WHERE name = 'old_db'").Scan(&engine); err != nil || engine != "postgresql" {
				t.Fatalf("database engine after upgrade: %q, %v", engine, err)
			}
		})
	}
}
