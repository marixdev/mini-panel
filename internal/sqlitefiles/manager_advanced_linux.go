//go:build linux

package sqlitefiles

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"unicode/utf8"

	"golang.org/x/sys/unix"
	"mpn/internal/sqlmanager"
)

// Schema operations are intentionally restricted to ordinary, complete
// main-schema tables. SQLite's own ALTER checks dependencies and constraints.
func managerComplete(ctx context.Context, tx *sql.Tx, table string, cols []sqlmanager.Column) (bool, error) {
	var total, hidden int
	e := tx.QueryRowContext(ctx, "SELECT count(*),coalesce(sum(hidden!=0),0) FROM pragma_table_xinfo(?, 'main')", table).Scan(&total, &hidden)
	return e == nil && total > 0 && total == len(cols) && hidden == 0, e
}
func managerSchemaKey(ctx context.Context, tx *sql.Tx, identity unix.Stat_t, table string) (string, error) {
	var version int64
	if e := tx.QueryRowContext(ctx, "PRAGMA main.schema_version").Scan(&version); e != nil {
		return "", e
	}
	raw, e := json.Marshal([]any{identity.Dev, identity.Ino, identity.Ctim, version, table})
	if e != nil {
		return "", e
	}
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:]), nil
}
func validNewManagerName(name string) bool {
	return validTableName(name) && !strings.HasPrefix(strings.ToLower(name), "sqlite_") && strings.TrimSpace(name) == name
}
func managerDataValue(c sqlmanager.Change) (any, error) {
	if c.Kind != "blob" {
		return managerValue(c)
	}
	if len(c.Text) > 8192 {
		return nil, errManager
	}
	return hex.DecodeString(c.Text)
}
func managerLiteral(c sqlmanager.Change) (string, error) {
	v, e := managerDataValue(c)
	if e != nil {
		return "", e
	}
	switch x := v.(type) {
	case nil:
		return "NULL", nil
	case string:
		return "'" + strings.ReplaceAll(x, "'", "''") + "'", nil
	case int64:
		return strconv.FormatInt(x, 10), nil
	case float64:
		if encoded := strconv.FormatFloat(x, 'g', -1, 64); strings.ContainsAny(encoded, ".eE") {
			return encoded, nil
		} else {
			return encoded + ".0", nil
		}
	case []byte:
		return "X'" + hex.EncodeToString(x) + "'", nil
	}
	return "", errManager
}
func managerDefinition(d sqlmanager.Definition, adding bool) (string, error) {
	if !validNewManagerName(d.Name) {
		return "", errManager
	}
	kind := strings.ToUpper(d.Type)
	switch kind {
	case "INTEGER", "REAL", "TEXT", "BLOB", "NUMERIC":
	default:
		return "", errManager
	}
	if adding && (d.Primary || d.Unique) {
		return "", errManager
	}
	field := quoteIdentifier(d.Name) + " " + kind
	if d.Primary {
		field += " PRIMARY KEY"
	}
	if d.NotNull {
		field += " NOT NULL"
	}
	if d.Unique {
		field += " UNIQUE"
	}
	if d.Default != nil {
		literal, e := managerLiteral(*d.Default)
		if e != nil {
			return "", e
		}
		field += " DEFAULT " + literal
	}
	return field, nil
}
func managerAdvanced(ctx context.Context, tx *sql.Tx, req sqlmanager.Request, identity unix.Stat_t) (any, error) {
	q := req.Params
	table := q.TableName
	expectTable := table
	if req.Command == "CreateTable" {
		expectTable = ""
	}
	key, e := managerSchemaKey(ctx, tx, identity, expectTable)
	if e != nil || q.SchemaKey != key {
		return nil, errManager
	}
	if req.Command == "CreateTable" {
		if !validNewManagerName(table) || len(q.Definitions) < 1 || len(q.Definitions) > managerColumns {
			return nil, errManager
		}
		fields := []string{}
		seen := map[string]bool{}
		primary := 0
		for _, d := range q.Definitions {
			name := strings.ToLower(d.Name)
			if seen[name] {
				return nil, errManager
			}
			seen[name] = true
			if d.Primary {
				primary++
			}
			if primary > 1 {
				return nil, errManager
			}
			field, e := managerDefinition(d, false)
			if e != nil {
				return nil, e
			}
			fields = append(fields, field)
		}
		if _, e = tx.ExecContext(ctx, "CREATE TABLE main."+quoteIdentifier(table)+" ("+strings.Join(fields, ",")+")"); e != nil {
			return nil, e
		}
		return map[string]string{"status": "ok"}, nil
	}
	cols, _, e := managerSchema(ctx, tx, table)
	if e != nil {
		return nil, e
	}
	complete, e := managerComplete(ctx, tx, table, cols)
	if e != nil || !complete {
		return nil, errManager
	}
	names := map[string]bool{}
	for _, c := range cols {
		names[c.Name] = true
	}
	qualified := "main." + quoteIdentifier(table)
	var statement string
	switch req.Command {
	case "RenameTable":
		if !validNewManagerName(q.NewName) {
			return nil, errManager
		}
		statement = "ALTER TABLE " + qualified + " RENAME TO " + quoteIdentifier(q.NewName)
	case "AddColumn":
		if len(q.Definitions) != 1 || len(cols) >= managerColumns {
			return nil, errManager
		}
		definition, e := managerDefinition(q.Definitions[0], true)
		if e != nil {
			return nil, e
		}
		statement = "ALTER TABLE " + qualified + " ADD COLUMN " + definition
	case "RenameColumn":
		if !names[q.ColumnName] || !validNewManagerName(q.NewName) {
			return nil, errManager
		}
		statement = "ALTER TABLE " + qualified + " RENAME COLUMN " + quoteIdentifier(q.ColumnName) + " TO " + quoteIdentifier(q.NewName)
	case "DropColumn":
		if !names[q.ColumnName] || q.Confirm != q.ColumnName || len(cols) < 2 {
			return nil, errManager
		}
		statement = "ALTER TABLE " + qualified + " DROP COLUMN " + quoteIdentifier(q.ColumnName)
	case "DropTable":
		if q.Confirm != table {
			return nil, errManager
		}
		statement = "DROP TABLE " + qualified
	case "InsertRows":
		if len(q.Records) < 1 || len(q.Records) > 100 {
			return nil, errManager
		}
		// Each record may omit columns to use declared defaults. Every insert
		// runs inside the single transaction; one bad row rolls back the batch.
		for _, record := range q.Records {
			if len(record) > len(cols) {
				return nil, errManager
			}
			fields, marks := []string{}, []string{}
			values := []any{}
			seen := map[string]bool{}
			for _, c := range record {
				if !names[c.Column] || seen[c.Column] {
					return nil, errManager
				}
				seen[c.Column] = true
				v, e := managerDataValue(c)
				if e != nil {
					return nil, e
				}
				fields = append(fields, quoteIdentifier(c.Column))
				marks = append(marks, "?")
				values = append(values, v)
			}
			sqlText := "INSERT INTO " + qualified + " DEFAULT VALUES"
			if len(fields) > 0 {
				sqlText = "INSERT INTO " + qualified + " (" + strings.Join(fields, ",") + ") VALUES (" + strings.Join(marks, ",") + ")"
			}
			result, e := tx.ExecContext(ctx, sqlText, values...)
			if e != nil {
				return nil, e
			}
			n, e := result.RowsAffected()
			if e != nil || n != 1 {
				return nil, errManager
			}
		}
		return map[string]int{"rowsAffected": len(q.Records)}, nil
	default:
		return nil, errManager
	}
	if _, e = tx.ExecContext(ctx, statement); e != nil {
		return nil, e
	}
	return map[string]string{"status": "ok"}, nil
}

// Export one explicitly bounded page of lossless typed values. Return a
// continuation offset, never a silently truncated cell or row.
func managerExport(ctx context.Context, tx *sql.Tx, q sqlmanager.Query, identity unix.Stat_t) (sqlmanager.Export, error) {
	out := sqlmanager.Export{Format: "mpn-sqlite-v1", Table: q.TableName, Rows: [][]sqlmanager.Change{}, Offset: q.Offset, NextOffset: q.Offset}
	if q.Limit < 1 || q.Limit > 100 || q.Offset < 0 || q.Offset > 1000000 {
		return out, errManager
	}
	cols, alias, e := managerSchema(ctx, tx, q.TableName)
	if e != nil {
		return out, e
	}
	complete, e := managerComplete(ctx, tx, q.TableName, cols)
	if e != nil || !complete {
		return out, errManager
	}
	out.Columns = cols
	where, args, e := managerWhere(cols, q.Condition)
	if e != nil {
		return out, e
	}
	fields, order := []string{}, []string{}
	for _, c := range cols {
		n := quoteIdentifier(c.Name)
		order = append(order, n)
		fields = append(fields, "typeof("+n+")", "CASE WHEN typeof("+n+")='null' THEN 0 ELSE length(CAST("+n+" AS BLOB)) END", "CASE WHEN typeof("+n+")='null' THEN '' WHEN length(CAST("+n+" AS BLOB))>4096 THEN '' WHEN typeof("+n+")='blob' THEN hex("+n+") WHEN typeof("+n+")='real' THEN printf('%!.26g',"+n+") ELSE CAST("+n+" AS TEXT) END")
	}
	if alias != "" {
		order = []string{quoteIdentifier(alias)}
	}
	args = append(args, q.Limit+1, q.Offset)
	rs, e := tx.QueryContext(ctx, "SELECT "+strings.Join(fields, ",")+" FROM main."+quoteIdentifier(q.TableName)+where+" ORDER BY "+strings.Join(order, ",")+" LIMIT ? OFFSET ?", args...)
	if e != nil {
		return out, e
	}
	defer rs.Close()
	used := 0
	for rs.Next() {
		if len(out.Rows) == q.Limit {
			out.HasMore = true
			break
		}
		kinds, values := make([]string, len(cols)), make([]string, len(cols))
		sizes := make([]int64, len(cols))
		dest := []any{}
		for i := range cols {
			dest = append(dest, &kinds[i], &sizes[i], &values[i])
		}
		if e = rs.Scan(dest...); e != nil {
			return out, e
		}
		record := []sqlmanager.Change{}
		for i, c := range cols {
			if sizes[i] > 4096 || !utf8.ValidString(values[i]) || strings.ContainsRune(values[i], 0) {
				return out, fmt.Errorf("export contains unsupported large or binary-text value")
			}
			cell := sqlmanager.Change{Column: c.Name, Kind: kinds[i], Text: values[i]}
			if _, e := managerDataValue(cell); e != nil {
				return out, errManager
			}
			record = append(record, cell)
		}
		raw, e := json.Marshal(record)
		if e != nil {
			return out, e
		}
		if len(raw) > 18<<10 {
			return out, errManager
		}
		if used+len(raw) > 18<<10 {
			out.HasMore = true
			break
		}
		used += len(raw) + 1
		out.Rows = append(out.Rows, record)
		out.NextOffset++
	}
	return out, rs.Err()
}
