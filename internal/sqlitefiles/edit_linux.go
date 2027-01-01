//go:build linux

package sqlitefiles

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"
	"unicode/utf8"

	"golang.org/x/sys/unix"
)

const maxCellBytes = 4096

type CellRequest struct {
	Table, Row, Column, Kind, Value, Token string
}

type Cell struct {
	Row, Column, Kind, Value, Token string
	Editable                        bool
}

// An ordinary rowid table must have an unshadowed rowid alias. Do not use
// an arbitrary column as a key; it might match more than one row.
func rowIDAlias(ctx context.Context, tx *sql.Tx, table string) (string, error) {
	var typ string
	var wr int
	if err := tx.QueryRowContext(ctx, "SELECT type, wr FROM pragma_table_list WHERE schema='main' AND name=?", table).Scan(&typ, &wr); err != nil {
		return "", err
	}
	if typ != "table" || wr != 0 || strings.HasPrefix(strings.ToLower(table), "sqlite_") {
		return "", nil
	}
	rs, err := tx.QueryContext(ctx, "SELECT name FROM pragma_table_xinfo(?, 'main')", table)
	if err != nil {
		return "", err
	}
	defer rs.Close()
	used := map[string]bool{}
	for rs.Next() {
		var name string
		if err := rs.Scan(&name); err != nil {
			return "", err
		}
		used[strings.ToLower(name)] = true
	}
	if err := rs.Err(); err != nil {
		return "", err
	}
	for _, alias := range []string{"rowid", "_rowid_", "oid"} {
		if !used[alias] {
			return alias, nil
		}
	}
	return "", nil
}

func (s *Store) cellDB(id, mode string) (*sql.DB, unix.Stat_t, error) {
	if !ValidID(id) {
		return nil, unix.Stat_t{}, fmt.Errorf("invalid SQLite ID")
	}
	name := id + ".sqlite3"
	initial, err := s.check(name, false)
	if err != nil {
		return nil, initial, err
	}
	for _, suffix := range []string{"-wal", "-shm", "-journal"} {
		if _, err := s.check(name+suffix, true); err != nil {
			return nil, initial, err
		}
	}
	db, err := sql.Open("sqlite", dsn(s.path(name), mode))
	if err != nil {
		return nil, initial, err
	}
	db.SetMaxOpenConns(1)
	return db, initial, nil
}

func readCell(ctx context.Context, tx *sql.Tx, in CellRequest) (Cell, string, int64, error) {
	var c Cell
	row, err := strconv.ParseInt(in.Row, 10, 64)
	if err != nil || !validTableName(in.Table) || !validTableName(in.Column) {
		return c, "", 0, fmt.Errorf("invalid cell")
	}
	alias, err := rowIDAlias(ctx, tx, in.Table)
	if err != nil || alias == "" {
		return c, "", 0, fmt.Errorf("no safe row ID")
	}
	var hidden int
	if err := tx.QueryRowContext(ctx, "SELECT hidden FROM pragma_table_xinfo(?, 'main') WHERE name=?", in.Table, in.Column).Scan(&hidden); err != nil || hidden != 0 {
		return c, "", 0, fmt.Errorf("invalid or generated column")
	}
	col := quoteIdentifier(in.Column)
	q := "SELECT typeof(" + col + "), CASE WHEN typeof(" + col + ")!='blob' AND length(CAST(" + col + " AS BLOB))<=4096 THEN CAST(" + col + " AS TEXT) END FROM main." + quoteIdentifier(in.Table) + " WHERE " + quoteIdentifier(alias) + "=?"
	var value sql.NullString
	if err := tx.QueryRowContext(ctx, q, row).Scan(&c.Kind, &value); err != nil {
		return c, "", 0, err
	}
	c.Row, c.Column = strconv.FormatInt(row, 10), in.Column
	c.Value = value.String
	c.Editable = c.Kind == "null" || (value.Valid && utf8.ValidString(c.Value) && !strings.ContainsRune(c.Value, 0))
	if c.Editable {
		digest := sha256.Sum256([]byte(c.Kind + "\x00" + c.Value))
		c.Token = hex.EncodeToString(digest[:])
	}
	return c, alias, row, nil
}

func (s *Store) Cell(ctx context.Context, id string, in CellRequest) (Cell, error) {
	db, initial, err := s.cellDB(id, "ro")
	if err != nil {
		return Cell{}, err
	}
	defer db.Close()
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return Cell{}, err
	}
	defer tx.Rollback()
	c, _, _, err := readCell(ctx, tx, in)
	if err != nil {
		return Cell{}, err
	}
	final, err := s.check(id+".sqlite3", false)
	if err != nil || !same(initial, final) {
		return Cell{}, fmt.Errorf("database changed")
	}
	return c, nil
}

func (s *Store) EditCell(ctx context.Context, id string, in CellRequest) error {
	if len(in.Value) > maxCellBytes || !utf8.ValidString(in.Value) || strings.ContainsRune(in.Value, 0) {
		return fmt.Errorf("invalid cell value")
	}
	var value any
	switch in.Kind {
	case "null":
	case "text":
		value = in.Value
	case "integer":
		n, err := strconv.ParseInt(in.Value, 10, 64)
		if err != nil {
			return err
		}
		value = n
	case "real":
		n, err := strconv.ParseFloat(in.Value, 64)
		if err != nil || math.IsInf(n, 0) || math.IsNaN(n) {
			return fmt.Errorf("invalid number")
		}
		value = n
	default:
		return fmt.Errorf("invalid cell type")
	}
	db, initial, err := s.cellDB(id, "rw")
	if err != nil {
		return err
	}
	defer db.Close()
	if _, err := db.ExecContext(ctx, "PRAGMA foreign_keys=ON"); err != nil {
		return err
	}
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	cell, alias, row, err := readCell(ctx, tx, in)
	if err != nil || !cell.Editable || cell.Token != in.Token {
		return fmt.Errorf("cell changed or not editable")
	}
	result, err := tx.ExecContext(ctx, "UPDATE main."+quoteIdentifier(in.Table)+" SET "+quoteIdentifier(in.Column)+"=? WHERE "+quoteIdentifier(alias)+"=?", value, row)
	if err != nil {
		return err
	}
	n, err := result.RowsAffected()
	if err != nil || n != 1 {
		return fmt.Errorf("expected one row")
	}
	final, err := s.check(id+".sqlite3", false)
	if err != nil || !same(initial, final) {
		return fmt.Errorf("database changed")
	}
	return tx.Commit()
}

// Remove only an idle database. SQLite's shared/reserved/pending byte range
// is locked exclusively while unlinking. Refuse journal/WAL files rather
// than losing committed changes or breaking an active application.
func (s *Store) Remove(id string) error {
	if !ValidID(id) {
		return fmt.Errorf("invalid SQLite ID")
	}
	name := id + ".sqlite3"
	initial, err := s.check(name, false)
	if err != nil {
		return err
	}
	fd, err := unix.Openat(int(s.dir.Fd()), name, unix.O_RDWR|unix.O_NOFOLLOW|unix.O_CLOEXEC|unix.O_NONBLOCK, 0)
	if err != nil {
		return err
	}
	f := os.NewFile(uintptr(fd), name)
	defer f.Close()
	var actual unix.Stat_t
	if err := unix.Fstat(fd, &actual); err != nil || !same(initial, actual) || actual.Nlink != 1 || actual.Uid != s.uid || actual.Mode&0077 != 0 || actual.Mode&unix.S_IFMT != unix.S_IFREG {
		return fmt.Errorf("database changed")
	}
	lock := unix.Flock_t{Type: unix.F_WRLCK, Whence: 0, Start: 0x40000000, Len: 512}
	if err := unix.FcntlFlock(f.Fd(), unix.F_SETLK, &lock); err != nil {
		return fmt.Errorf("database is busy; stop the application first")
	}
	for _, suffix := range []string{"-wal", "-shm", "-journal"} {
		var st unix.Stat_t
		if err := unix.Fstatat(int(s.dir.Fd()), name+suffix, &st, unix.AT_SYMLINK_NOFOLLOW); err != unix.ENOENT {
			return fmt.Errorf("database has journal or WAL files; stop the application first")
		}
	}
	final, err := s.check(name, false)
	if err != nil || !same(initial, final) {
		return fmt.Errorf("database changed")
	}
	if err := unix.Unlinkat(int(s.dir.Fd()), name, 0); err != nil {
		return err
	}
	return s.dir.Sync()
}
