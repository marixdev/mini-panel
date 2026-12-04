package dbadmin

import (
	"bytes"
	"errors"
	"fmt"
	"os/exec"
	"strings"
	"time"
)

// PostgreSQL. Every database gets one role with the same name that owns it, and the database is closed to every other role
// (REVOKE ... FROM PUBLIC), so a site's role can reach its own database and nothing else. The SQL goes to psql on standard input,
// run as the postgres account, which reaches the server over its socket with peer authentication: no password of the server is
// kept anywhere. Names are checked by ValidName and always double-quoted; passwords are checked by ValidPassword, which keeps out
// every character that would need escaping in a string.

// Engines of the databases the panel makes.
const (
	EngineMySQL    = "mysql" // MariaDB or MySQL: the server of the machine's "database" service
	EnginePostgres = "postgresql"
)

// ValidEngine reports whether e is an engine the panel makes databases on. "" is the MySQL family, for records made before there
// was a choice.
func ValidEngine(e string) bool { return e == "" || e == EngineMySQL || e == EnginePostgres }

// PGRunner runs psql as the postgres account. Psql is the path of the client of the installed version.
type PGRunner struct{ Psql string }

func (r PGRunner) Run(sql string) (string, error) {
	// -X: no ~/.psqlrc; -A -t: bare values, one per line; ON_ERROR_STOP: the first failed statement fails the whole run.
	cmd := exec.Command("runuser", "-u", "postgres", "--", r.Psql, "-X", "-q", "-A", "-t", "-v", "ON_ERROR_STOP=1", "-d", "postgres")
	cmd.Stdin = strings.NewReader(sql)
	cmd.Dir = "/" // the postgres account may not enter the directory mpn was started in
	var out, errb bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errb
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("psql: %s", strings.TrimSpace(errb.String()))
	}
	return out.String(), nil
}

// PGAdmin manages the databases of sites on the local PostgreSQL server.
type PGAdmin struct{ R Runner }

func pgInUseSQL(name string) string {
	return fmt.Sprintf("SELECT (SELECT count(*) FROM pg_database WHERE datname = '%[1]s') + (SELECT count(*) FROM pg_roles WHERE rolname = '%[1]s');\n", name)
}

// pgCreateSQL makes the role, then the database it owns. CREATE DATABASE cannot run inside a transaction, so the statements run one
// by one; a failure part way is cleaned up by the caller with pgDropSQL.
func pgCreateSQL(name, pw string) string {
	return fmt.Sprintf("CREATE ROLE \"%[1]s\" LOGIN PASSWORD '%[2]s';\n"+
		"CREATE DATABASE \"%[1]s\" OWNER \"%[1]s\" ENCODING 'UTF8' TEMPLATE template0;\n"+
		"REVOKE ALL ON DATABASE \"%[1]s\" FROM PUBLIC;\n", name, pw)
}

func pgPasswordSQL(name, pw string) string {
	return fmt.Sprintf("ALTER ROLE \"%s\" PASSWORD '%s';\n", name, pw)
}

// pgDropSQL ends the open connections (WITH (FORCE), PostgreSQL 13 and newer), then drops the database and its role.
func pgDropSQL(name string) string {
	return fmt.Sprintf("DROP DATABASE IF EXISTS \"%[1]s\" WITH (FORCE);\nDROP ROLE IF EXISTS \"%[1]s\";\n", name)
}

func (a PGAdmin) InUse(name string) (bool, error) {
	if !ValidName(name) {
		return false, fmt.Errorf("invalid name %q", name)
	}
	out, err := a.R.Run(pgInUseSQL(name))
	if err != nil {
		return false, err
	}
	return strings.TrimSpace(out) != "0", nil
}

// Create makes the role and its database. Like Admin.Create it refuses a name that exists already, as a database or as a role.
func (a PGAdmin) Create(name, password string) error {
	if !ValidName(name) {
		return fmt.Errorf("invalid name %q: use a-z, 0-9 and _, at most 32 characters", name)
	}
	if !ValidPassword(password) {
		return errors.New("invalid password: 12 to 64 printable characters without space, quotes, backslash or backtick")
	}
	used, err := a.InUse(name)
	if err != nil {
		return err
	}
	if used {
		return fmt.Errorf("a database or role named %q already exists on the server", name)
	}
	if _, err := a.R.Run(pgCreateSQL(name, password)); err != nil {
		_, _ = a.R.Run(pgDropSQL(name))
		return redact(err, password)
	}
	return nil
}

func (a PGAdmin) SetPassword(name, password string) error {
	if !ValidName(name) {
		return fmt.Errorf("invalid name %q", name)
	}
	if !ValidPassword(password) {
		return errors.New("invalid password: 12 to 64 printable characters without space, quotes, backslash or backtick")
	}
	used, err := a.InUse(name)
	if err != nil {
		return err
	}
	if !used {
		return fmt.Errorf("no database or role named %q on the server", name)
	}
	_, err = a.R.Run(pgPasswordSQL(name, password))
	return redact(err, password)
}

func (a PGAdmin) Drop(name string) error {
	if !ValidName(name) {
		return fmt.Errorf("invalid name %q", name)
	}
	_, err := a.R.Run(pgDropSQL(name))
	return err
}

// The temporary roles of the web tool (Adminer) follow the same naming as the temporary users of phpMyAdmin (see temp.go): the name
// carries the moment it expires. The server enforces that moment as well (VALID UNTIL). The role is a member of the database's own
// role and every session of it switches to that role at once (ALTER ROLE ... SET role), so what is made through the tool belongs to
// the site's role and stays when the temporary role is dropped.

func pgTempCreateSQL(user, pw, db string, expires time.Time) string {
	return fmt.Sprintf("CREATE ROLE \"%[1]s\" LOGIN PASSWORD '%[2]s' VALID UNTIL '%[4]s' CONNECTION LIMIT 6 IN ROLE \"%[3]s\";\n"+
		"ALTER ROLE \"%[1]s\" SET role = '%[3]s';\n", user, pw, db, expires.UTC().Format("2006-01-02 15:04:05+00"))
}

func pgTempDropSQL(user string) string {
	return fmt.Sprintf("SELECT pg_terminate_backend(pid) FROM pg_stat_activity WHERE usename = '%[1]s';\nDROP ROLE IF EXISTS \"%[1]s\";\n", user)
}

// CreateTemp makes a temporary role for one database. The caller has already checked that the database is one the panel manages.
func (a PGAdmin) CreateTemp(db string, now time.Time) (TempUser, error) {
	if !ValidName(db) {
		return TempUser{}, fmt.Errorf("invalid database name %q", db)
	}
	used, err := a.InUse(db)
	if err != nil {
		return TempUser{}, err
	}
	if !used {
		return TempUser{}, fmt.Errorf("no database named %q on the server", db)
	}
	exp := now.Add(TempTTL)
	name, err := newTempName(exp)
	if err != nil {
		return TempUser{}, err
	}
	pw, err := NewPassword()
	if err != nil {
		return TempUser{}, err
	}
	if _, err := a.R.Run(pgTempCreateSQL(name, pw, db, exp)); err != nil {
		_, _ = a.R.Run(pgTempDropSQL(name))
		return TempUser{}, redact(err, pw)
	}
	return TempUser{Name: name, Password: pw, Expires: exp}, nil
}

func (a PGAdmin) DropTemp(name string) error {
	if !ValidTempName(name) {
		return fmt.Errorf("%q is not a temporary user", name)
	}
	_, err := a.R.Run(pgTempDropSQL(name))
	return err
}

// CleanTemp drops every temporary role whose time has passed and returns their names.
func (a PGAdmin) CleanTemp(now time.Time) ([]string, error) {
	out, err := a.R.Run("SELECT rolname FROM pg_roles WHERE rolname LIKE 'pma\\_%';\n")
	if err != nil {
		return nil, err
	}
	var dropped []string
	var first error
	for _, line := range strings.Split(out, "\n") {
		name := strings.TrimSpace(line)
		exp, ok := TempExpiry(name)
		if !ok || exp.After(now) {
			continue
		}
		if err := a.DropTemp(name); err != nil {
			if first == nil {
				first = err
			}
			continue
		}
		dropped = append(dropped, name)
	}
	return dropped, first
}
