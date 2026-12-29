//go:build linux

package sqlitefiles

import (
    "context"
    "database/sql"
    "fmt"
    "strings"
    "unicode/utf8"
)

// Preview is a bounded, read-only view of a managed database. It deliberately
// accepts no SQL, paths, PRAGMAs, views, or virtual tables from the caller.
type Preview struct {
    Tables []string
    Table string
    Columns []string
    Rows [][]string
}

func validTableName(name string) bool {
    return len(name) > 0 && len(name) <= 128 && utf8.ValidString(name) && !strings.ContainsRune(name, 0)
}

func quoteIdentifier(name string) string {
    return `"` + strings.ReplaceAll(name, `"`, `""`) + `"`
}

func (s *Store) Browse(ctx context.Context, id, table string) (Preview, error) {
    p := Preview{Tables: []string{}}
    if !ValidID(id) || (table != "" && !validTableName(table)) {
        return p, fmt.Errorf("invalid database ID or table")
    }
    name := id + ".sqlite3"
    initial, err := s.check(name, false)
    if err != nil { return p, err }
    for _, suffix := range []string{"-wal", "-shm", "-journal"} {
        if _, err := s.check(name+suffix, true); err != nil { return p, err }
    }
    db, err := sql.Open("sqlite", dsn(s.path(name), "ro"))
    if err != nil { return p, err }
    defer db.Close()
    db.SetMaxOpenConns(1)
    if _, err := db.ExecContext(ctx, "PRAGMA query_only=ON"); err != nil { return p, err }
    // Use one consistent read transaction, so a table cannot become a view
    // or virtual table between the catalog check and the preview query.
    tx, err := db.BeginTx(ctx, nil)
    if err != nil { return p, err }
    defer tx.Rollback()
    rs, err := tx.QueryContext(ctx, "SELECT name FROM pragma_table_list WHERE schema='main' AND type='table' AND name NOT LIKE 'sqlite_%' AND length(CAST(name AS BLOB))<=128 ORDER BY name LIMIT 50")
    if err != nil { return p, err }
    found := false
    for rs.Next() {
        var n string
        if err := rs.Scan(&n); err != nil { rs.Close(); return p, err }
        if !validTableName(n) { continue }
        p.Tables = append(p.Tables, n)
        if n == table { found = true }
    }
    err = rs.Err()
    rs.Close()
    if err != nil { return p, err }
    if table != "" {
        if !found { return p, fmt.Errorf("table is not available for preview") }
        p.Table = table
        rs, err = tx.QueryContext(ctx, "SELECT name FROM pragma_table_xinfo(?, 'main') WHERE hidden=0 AND length(CAST(name AS BLOB))<=128 ORDER BY cid LIMIT 20", table)
        if err != nil { return p, err }
        var fields []string
        for rs.Next() {
            var n string
            if err := rs.Scan(&n); err != nil { rs.Close(); return p, err }
            if !validTableName(n) { continue }
            p.Columns = append(p.Columns, n)
            q := quoteIdentifier(n)
            // Limit data in SQLite, not after allocating a potentially huge
            // BLOB in the Go worker. Binary cells get a short hex preview.
            fields = append(fields, "CASE typeof("+q+") WHEN 'null' THEN 'NULL' WHEN 'blob' THEN '0x'||hex(substr("+q+",1,32)) ELSE CAST(substr(CAST("+q+" AS BLOB),1,64) AS TEXT) END")
        }
        err = rs.Err()
        rs.Close()
        if err != nil { return p, err }
        if len(fields)>0 {
            rs, err = tx.QueryContext(ctx, "SELECT "+strings.Join(fields,",")+" FROM main."+quoteIdentifier(table)+" LIMIT 20")
            if err != nil { return p, err }
            defer rs.Close()
            for rs.Next() {
                cells := make([]string,len(fields))
                dest := make([]any,len(fields))
                for i := range cells { dest[i] = &cells[i] }
                if err := rs.Scan(dest...); err != nil { return p, err }
                p.Rows = append(p.Rows,cells)
            }
            if err := rs.Err(); err != nil { return p, err }
            rs.Close()
        }
    }
    if err := tx.Commit(); err != nil { return p, err }
    final, err := s.check(name,false)
    if err != nil || !same(initial,final) { return Preview{}, fmt.Errorf("SQLite database changed during preview") }
    return p,nil
}
