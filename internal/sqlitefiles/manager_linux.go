//go:build linux

package sqlitefiles

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
	"unicode/utf8"

	"golang.org/x/sys/unix"
	"mpn/internal/sqlmanager"
)

var errManager = errors.New("invalid or stale SQLite manager request")

const managerColumns = 32
const managerBytes = 176 << 10

func managerTables(ctx context.Context, tx *sql.Tx) ([]string, error) {
	rs, e := tx.QueryContext(ctx, "SELECT name FROM pragma_table_list WHERE schema='main' AND type='table' AND substr(lower(name),1,7)!='sqlite_' AND length(CAST(name AS BLOB))<=128 ORDER BY name LIMIT 100")
	if e != nil {
		return nil, e
	}
	defer rs.Close()
	out := []string{}
	for rs.Next() {
		var name string
		if e = rs.Scan(&name); e != nil {
			return nil, e
		}
		if validTableName(name) {
			out = append(out, name)
		}
	}
	return out, rs.Err()
}
func managerSchema(ctx context.Context, tx *sql.Tx, table string) ([]sqlmanager.Column, string, error) {
	if !validTableName(table) || strings.HasPrefix(strings.ToLower(table), "sqlite_") {
		return nil, "", errManager
	}
	var typ string
	if e := tx.QueryRowContext(ctx, "SELECT type FROM pragma_table_list WHERE schema='main' AND name=?", table).Scan(&typ); e != nil || typ != "table" {
		return nil, "", errManager
	}
	alias, e := rowIDAlias(ctx, tx, table)
	if e != nil {
		return nil, "", e
	}
	rs, e := tx.QueryContext(ctx, "SELECT name,type,pk,hidden FROM pragma_table_xinfo(?, 'main') ORDER BY cid LIMIT 33", table)
	if e != nil {
		return nil, "", e
	}
	defer rs.Close()
	cols := []sqlmanager.Column{}
	complete := true
	for rs.Next() {
		var c sqlmanager.Column
		var hidden int
		if e = rs.Scan(&c.Name, &c.DataType, &c.PK, &hidden); e != nil {
			return nil, "", e
		}
		if !validTableName(c.Name) || len(c.DataType) > 128 || hidden != 0 {
			complete = false
			continue
		}
		if len(cols) >= managerColumns {
			complete = false
			continue
		}
		cols = append(cols, c)
	}
	if !complete {
		alias = ""
	}
	return cols, alias, rs.Err()
}
func managerFields(cols []sqlmanager.Column) string {
	fields := []string{}
	for _, c := range cols {
		q := quoteIdentifier(c.Name)
		fields = append(fields, "typeof("+q+")", "CASE WHEN typeof("+q+")='null' THEN '' WHEN typeof("+q+")='blob' THEN hex(substr("+q+",1,32)) WHEN typeof("+q+")='real' THEN printf('%!.26g',"+q+") WHEN length(CAST("+q+" AS BLOB))<=4096 THEN CAST("+q+" AS TEXT) ELSE CAST(substr(CAST("+q+" AS BLOB),1,128) AS TEXT) END", "CASE WHEN typeof("+q+")='blob' OR length(CAST("+q+" AS BLOB))>4096 THEN 1 ELSE 0 END")
	}
	return strings.Join(fields, ",")
}

type managerScanner interface{ Scan(...any) error }

func managerRow(rs managerScanner, cols []sqlmanager.Column, alias, table string, identity unix.Stat_t) (sqlmanager.Row, error) {
	row := sqlmanager.Row{Values: map[string]sqlmanager.Cell{}}
	var rowID string
	kinds, texts := make([]string, len(cols)), make([]string, len(cols))
	trunc := make([]int, len(cols))
	dest := []any{&rowID}
	for i := range cols {
		dest = append(dest, &kinds[i], &texts[i], &trunc[i])
	}
	if e := rs.Scan(dest...); e != nil {
		return row, e
	}
	safe := alias != "" && rowID != ""
	for i, c := range cols {
		cell := sqlmanager.Cell{Kind: kinds[i], Text: strings.ToValidUTF8(texts[i], "�"), Truncated: trunc[i] != 0 || !utf8.ValidString(texts[i]) || strings.ContainsRune(texts[i], 0)}
		if cell.Truncated || cell.Kind == "blob" {
			safe = false
		}
		cell.Editable = !cell.Truncated && cell.Kind != "blob" && c.PK == 0
		row.Values[c.Name] = cell
	}
	if safe {
		// The digest includes all ordinary columns, storage classes and file identity.
		// Changed rows, replaced databases and changed schemas invalidate the token.
		b, e := json.Marshal(struct {
			Table, Alias, Row string
			Dev, Inode        uint64
			CTime             unix.Timespec
			Cols              []sqlmanager.Column
			Kinds, Texts      []string
		}{table, alias, rowID, uint64(identity.Dev), uint64(identity.Ino), identity.Ctim, cols, kinds, texts})
		if e != nil {
			return row, e
		}
		sum := sha256.Sum256(b)
		key := rowID + ":" + hex.EncodeToString(sum[:])
		row.Key = &key
	} else {
		for name, c := range row.Values {
			c.Editable = false
			row.Values[name] = c
		}
	}
	return row, nil
}
func managerWhere(cols []sqlmanager.Column, condition sqlmanager.Condition) (string, []any, error) {
	if len(condition.Cases) > 12 || (condition.LogicalOperator != "" && condition.LogicalOperator != "and" && condition.LogicalOperator != "or") {
		return "", nil, errManager
	}
	allowed := map[string]bool{}
	for _, c := range cols {
		allowed[c.Name] = true
	}
	parts := []string{}
	args := []any{}
	ops := map[string]string{"eq": "=", "neq": "!=", "like": "LIKE", "lt": "<", "lte": "<=", "gt": ">", "gte": ">="}
	for _, f := range condition.Cases {
		if !allowed[f.Column] || len(f.Value) > 4096 || !utf8.ValidString(f.Value) || strings.ContainsRune(f.Value, 0) {
			return "", nil, errManager
		}
		q := quoteIdentifier(f.Column)
		switch f.Operator {
		case "null":
			parts = append(parts, q+" IS NULL")
		case "notnull":
			parts = append(parts, q+" IS NOT NULL")
		default:
			op, ok := ops[f.Operator]
			if !ok {
				return "", nil, errManager
			}
			parts = append(parts, q+" "+op+" ?")
			args = append(args, f.Value)
		}
	}
	if len(parts) == 0 {
		return "", args, nil
	}
	join := " AND "
	if condition.LogicalOperator == "or" {
		join = " OR "
	}
	return " WHERE " + strings.Join(parts, join), args, nil
}
func managerGet(ctx context.Context, tx *sql.Tx, q sqlmanager.Query, identity unix.Stat_t) (sqlmanager.Page, error) {
	p := sqlmanager.Page{Rows: []sqlmanager.Row{}, TableInfo: sqlmanager.TableInfo{Columns: []sqlmanager.Column{}}}
	if q.Limit < 1 || q.Limit > 100 || q.Offset < 0 || q.Offset > 1000000 {
		return p, errManager
	}
	cols, alias, e := managerSchema(ctx, tx, q.TableName)
	if e != nil {
		return p, e
	}
	p.TableInfo.Columns = cols
	if complete, err := managerComplete(ctx, tx, q.TableName, cols); err == nil && complete {
		p.TableInfo.SchemaKey, e = managerSchemaKey(ctx, tx, identity, q.TableName)
		if e != nil {
			return p, e
		}
		p.TableInfo.CanAlter = true
	}
	where, args, e := managerWhere(cols, q.Condition)
	if e != nil {
		return p, e
	}
	table := "main." + quoteIdentifier(q.TableName)
	if e = tx.QueryRowContext(ctx, "SELECT count(*) FROM "+table+where, args...).Scan(&p.TableInfo.Count); e != nil {
		return p, e
	}
	if len(cols) == 0 {
		return p, nil
	}
	row, order := "''", ""
	if alias != "" {
		row = "CAST(" + quoteIdentifier(alias) + " AS TEXT)"
		order = " ORDER BY " + quoteIdentifier(alias)
	} else {
		// Read-only tables have no safe rowid; order by shown columns for stable pagination where possible.
		var names []string
		for _, c := range cols {
			names = append(names, quoteIdentifier(c.Name))
		}
		order = " ORDER BY " + strings.Join(names, ",")
	}
	args = append(args, q.Limit+1, q.Offset)
	rs, e := tx.QueryContext(ctx, "SELECT "+row+","+managerFields(cols)+" FROM "+table+where+order+" LIMIT ? OFFSET ?", args...)
	if e != nil {
		return p, e
	}
	defer rs.Close()
	used := 0
	for rs.Next() {
		if len(p.Rows) == q.Limit {
			p.HasMore = true
			break
		}
		item, e := managerRow(rs, cols, alias, q.TableName, identity)
		if e != nil {
			return p, e
		}
		b, e := json.Marshal(item)
		if e != nil {
			return p, e
		}
		// Even a single very wide row must fit. Reject it rather than emit broken
		// JSON through the root helper or silently skip rows.
		if len(b) > managerBytes {
			return p, errManager
		}
		if used+len(b) > managerBytes {
			p.HasMore = true
			break
		}
		used += len(b) + 1
		p.Rows = append(p.Rows, item)
	}
	return p, rs.Err()
}
func managerVerify(ctx context.Context, tx *sql.Tx, q sqlmanager.Query, key string, cols []sqlmanager.Column, alias string, identity unix.Stat_t) (sqlmanager.Row, int64, error) {
	id, digest, ok := strings.Cut(key, ":")
	n, e := strconv.ParseInt(id, 10, 64)
	if !ok || e != nil || len(digest) != 64 || alias == "" || len(cols) == 0 {
		return sqlmanager.Row{}, 0, errManager
	}
	row, e := managerRow(tx.QueryRowContext(ctx, "SELECT CAST("+quoteIdentifier(alias)+" AS TEXT),"+managerFields(cols)+" FROM main."+quoteIdentifier(q.TableName)+" WHERE "+quoteIdentifier(alias)+"=?", n), cols, alias, q.TableName, identity)
	if e != nil || row.Key == nil || *row.Key != key {
		return row, 0, errManager
	}
	return row, n, nil
}
func managerValue(c sqlmanager.Change) (any, error) {
	if len(c.Text) > 4096 || !utf8.ValidString(c.Text) || strings.ContainsRune(c.Text, 0) {
		return nil, errManager
	}
	switch c.Kind {
	case "null":
		return nil, nil
	case "text":
		return c.Text, nil
	case "integer":
		return strconv.ParseInt(c.Text, 10, 64)
	case "real":
		n, e := strconv.ParseFloat(c.Text, 64)
		if e != nil || math.IsNaN(n) || math.IsInf(n, 0) {
			return nil, errManager
		}
		return n, nil
	default:
		return nil, errManager
	}
}
func managerWrite(ctx context.Context, tx *sql.Tx, req sqlmanager.Request, identity unix.Stat_t) (any, error) {
	q := req.Params
	cols, alias, e := managerSchema(ctx, tx, q.TableName)
	if e != nil || alias == "" {
		return nil, errManager
	}
	table := "main." + quoteIdentifier(q.TableName)
	where := " WHERE " + quoteIdentifier(alias) + "=?"
	if req.Command == "UpdateRow" {
		if len(q.Changes) != 1 {
			return nil, errManager
		}
		c := q.Changes[0]
		r, n, e := managerVerify(ctx, tx, q, q.Key, cols, alias, identity)
		if e != nil || !r.Values[c.Column].Editable {
			return nil, errManager
		}
		v, e := managerValue(c)
		if e != nil {
			return nil, e
		}
		res, e := tx.ExecContext(ctx, "UPDATE "+table+" SET "+quoteIdentifier(c.Column)+"=?"+where, v, n)
		if e != nil {
			return nil, e
		}
		affected, e := res.RowsAffected()
		if e != nil || affected != 1 {
			return nil, errManager
		}
		return map[string]string{"status": "ok"}, nil
	}
	if req.Command != "DeleteRows" || len(q.Keys) == 0 || len(q.Keys) > 50 {
		return nil, errManager
	}
	seen := map[int64]bool{}
	ids := []int64{}
	for _, key := range q.Keys {
		_, id, e := managerVerify(ctx, tx, q, key, cols, alias, identity)
		if e != nil || seen[id] {
			return nil, errManager
		}
		seen[id] = true
		ids = append(ids, id)
	}
	for _, id := range ids {
		res, e := tx.ExecContext(ctx, "DELETE FROM "+table+where, id)
		if e != nil {
			return nil, e
		}
		n, e := res.RowsAffected()
		if e != nil || n != 1 {
			return nil, errManager
		}
	}
	return map[string]int{"rowsAffected": len(ids)}, nil
}
func (s *Store) Manager(ctx context.Context, id string, req sqlmanager.Request, write bool) (any, error) {
	if write && !sqlmanager.IsWrite(req.Command) || !write && !sqlmanager.IsRead(req.Command) {
		return nil, errManager
	}
	mode := "ro"
	if write {
		mode = "rw"
	}
	db, identity, e := s.cellDB(id, mode)
	if e != nil {
		return nil, e
	}
	defer db.Close()
	pragma := "PRAGMA query_only=ON"
	if write {
		pragma = "PRAGMA foreign_keys=ON"
	}
	if _, e = db.ExecContext(ctx, pragma); e != nil {
		return nil, e
	}
	tx, e := db.BeginTx(ctx, nil)
	if e != nil {
		return nil, e
	}
	defer tx.Rollback()
	var out any
	switch req.Command {
	case "ListTables":
		names, err := managerTables(ctx, tx)
		e = err
		if e == nil {
			var key string
			key, e = managerSchemaKey(ctx, tx, identity, "")
			out = map[string]any{"tables": names, "schemaKey": key}
		}
	case "GetTable":
		out, e = managerGet(ctx, tx, req.Params, identity)
	case "ExportRows":
		out, e = managerExport(ctx, tx, req.Params, identity)
	case "UpdateRow", "DeleteRows":
		out, e = managerWrite(ctx, tx, req, identity)
	case "CreateTable", "RenameTable", "AddColumn", "RenameColumn", "DropColumn", "DropTable", "InsertRows":
		out, e = managerAdvanced(ctx, tx, req, identity)
	default:
		e = errManager
	}
	if e != nil {
		return nil, e
	}
	final, e := s.check(id+".sqlite3", false)
	if e != nil || !same(identity, final) {
		return nil, fmt.Errorf("database changed")
	}
	if e = tx.Commit(); e != nil {
		return nil, e
	}
	return out, nil
}
