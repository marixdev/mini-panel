package store

import (
	"database/sql"
	"fmt"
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

func TestConcurrentOpenMigratesOnce(t *testing.T) {
	for _, old := range []bool{false, true} {
		t.Run(fmt.Sprintf("old=%t", old), func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "shared.db")
			if old {
				db, err := sql.Open("sqlite", path)
				if err != nil {
					t.Fatal(err)
				}
				for _, q := range []string{
					schemaV1, "PRAGMA user_version = 1",
					`INSERT INTO sites (name, kind, system_user, root_dir, php_version, created_at) VALUES ('old','php','old','/home/old/htdocs','8.4',1)`,
					`INSERT INTO hostnames (hostname, site_id, position) VALUES ('old.example.com', 1, 0)`,
				} {
					if _, err := db.Exec(q); err != nil {
						db.Close()
						t.Fatal(err)
					}
				}
				if err := db.Close(); err != nil {
					t.Fatal(err)
				}
			}
			const n = 12
			start := make(chan struct{})
			errs := make(chan error, n)
			for i := 0; i < n; i++ {
				go func() {
					<-start
					s, err := Open(path)
					if err != nil {
						errs <- err
						return
					}
					defer s.Close()
					var v, fk int
					if err := s.db.QueryRow("PRAGMA user_version").Scan(&v); err != nil {
						errs <- err
						return
					}
					if err := s.db.QueryRow("PRAGMA foreign_keys").Scan(&fk); err != nil {
						errs <- err
						return
					}
					if v != schemaVersion || fk != 1 {
						errs <- fmt.Errorf("version=%d foreign_keys=%d", v, fk)
						return
					}
					if old {
						got, err := s.GetSite("old")
						if err != nil || len(got.Hostnames) != 1 || got.Hostnames[0] != "old.example.com" {
							errs <- fmt.Errorf("old site after concurrent upgrade: %+v %v", got, err)
							return
						}
					}
					errs <- nil
				}()
			}
			close(start)
			for i := 0; i < n; i++ {
				if err := <-errs; err != nil {
					t.Error(err)
				}
			}
		})
	}
}
