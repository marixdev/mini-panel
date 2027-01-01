package main

import (
	"errors"
	"os"
	"path/filepath"
	"sort"
	"time"

	"mpn/internal/dbadmin"
	"mpn/internal/distro"
	"mpn/internal/services"
	"mpn/internal/store"
)

// dbOps is what the commands of "mpn db" ask of a database server, whichever it is.
type dbOps interface {
	InUse(name string) (bool, error)
	Create(name, password string) error
	SetPassword(name, password string) error
	Drop(name string) error
	CreateTemp(db string, now time.Time) (dbadmin.TempUser, error)
	DropTemp(name string) error
	CleanTemp(now time.Time) ([]string, error)
}

// pgPsql finds the client of the newest PostgreSQL that is installed (Debian: /usr/lib/postgresql/18/bin, EL: /usr/pgsql-18/bin).
func pgPsql() (string, error) {
	if distro.HostFamily() == distro.Alpine {
		p := "/usr/bin/psql"
		if _, err := os.Stat(p); err != nil {
			return "", err
		}
		return p, nil
	}
	var found []string
	for _, g := range []string{"/usr/lib/postgresql/*/bin/psql", "/usr/pgsql-*/bin/psql"} {
		m, _ := filepath.Glob(g)
		found = append(found, m...)
	}
	if len(found) == 0 {
		return "", errors.New("PostgreSQL is not installed; install it on the Services page first")
	}
	sort.Strings(found)
	return found[len(found)-1], nil
}

// pgAdmin returns the admin of the PostgreSQL server of this machine. Callers use it only after -apply was given.
func pgAdmin() dbadmin.PGAdmin {
	requireLinuxRoot()
	psql, err := pgPsql()
	fail(err)
	return dbadmin.PGAdmin{R: dbadmin.PGRunner{Psql: psql}}
}

// adminFor returns the admin of the server a database lives on.
func adminFor(engine string) dbOps {
	if engine == dbadmin.EnginePostgres {
		return pgAdmin()
	}
	return dbAdmin()
}

// postgresInstalled says whether this machine runs PostgreSQL.
func postgresInstalled() bool { return unitOf(services.Postgres) != "" }

// pgDump finds pg_dump next to the client in use.
func pgDump() (string, error) {
	psql, err := pgPsql()
	if err != nil {
		return "", err
	}
	d := filepath.Join(filepath.Dir(psql), "pg_dump")
	if _, err := os.Stat(d); err != nil {
		return "", err
	}
	return d, nil
}

// splitByEngine sorts the databases of a site by the server they live on.
func splitByEngine(dbs []store.Database) (mysql, pg []string) {
	for _, d := range dbs {
		if d.Engine == dbadmin.EnginePostgres {
			pg = append(pg, d.Name)
		} else {
			mysql = append(mysql, d.Name)
		}
	}
	return mysql, pg
}
