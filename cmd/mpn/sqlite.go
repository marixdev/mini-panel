package main

import (
	"compress/gzip"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/user"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"time"

	"mpn/internal/backup"
	"mpn/internal/provision"
	"mpn/internal/resourceprofile"
	"mpn/internal/services"
	"mpn/internal/site"
	"mpn/internal/sqlitefiles"
	"mpn/internal/sqlmanager"
)

const sqliteMaxImage = int64(64 << 30)

// Only the parent opens the root-owned backup archive. The child receives
// bytes on stdin/stdout and has no root UID, supplementary groups or inherited
// environment. The worker can also be invoked directly by the site account,
// but its file API refuses every other UID.
func sqliteIdentity(name, account string) site.Site {
	return site.Site{Name: name, User: account, Kind: site.Static, Root: "/home/" + account + "/htdocs", Hostnames: []string{"sqlite.invalid"}}
}

func sqliteCommand(ctx context.Context, s site.Site, op, id string) (*exec.Cmd, error) {
	if err := s.Validate(); err != nil {
		return nil, err
	}
	u, err := user.Lookup(s.User)
	if err != nil {
		return nil, err
	}
	uid, e1 := strconv.ParseUint(u.Uid, 10, 32)
	gid, e2 := strconv.ParseUint(u.Gid, 10, 32)
	if e1 != nil || e2 != nil || uid == 0 || gid == 0 || u.Name != provision.AccountMark(s.Name) || u.HomeDir != "/home/"+s.User {
		return nil, errors.New("SQLite requires the marked website account")
	}
	cmd := exec.CommandContext(ctx, mpnPath, "sqlite-worker", op, s.Name, s.User, id)
	cmd.Dir = "/"
	cmd.Env = []string{"HOME=" + u.HomeDir, "PATH=/usr/bin:/bin", "LANG=C"}
	cmd.SysProcAttr = &syscall.SysProcAttr{Credential: &syscall.Credential{Uid: uint32(uid), Gid: uint32(gid), Groups: []uint32{}}}
	cmd.Stderr = os.Stderr
	return cmd, nil
}

func runSQLiteWorker(args []string) {
	if len(args) != 4 || os.Geteuid() == 0 {
		fail(errors.New("SQLite worker requires a website UID"))
	}
	op, name, account, id := args[0], args[1], args[2], args[3]
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Minute)
	defer cancel()
	s := sqliteIdentity(name, account)
	var st *sqlitefiles.Store
	var err error
	if op == "create" || op == "restore" {
		st, err = sqlitefiles.OpenSite(s)
	} else {
		st, err = sqlitefiles.OpenExistingSite(s)
	}
	if op == "list" && errors.Is(err, os.ErrNotExist) {
		printJSON([]string{})
		return
	}
	fail(err)
	defer st.Close()
	switch op {
	case "list":
		ids, err := st.List()
		fail(err)
		printJSON(ids)
	case "create":
		fail(st.Create(ctx, id))
	case "remove":
		fail(st.Remove(id))
	case "cell", "edit":
		var input sqlitefiles.CellRequest
		raw, err := io.ReadAll(io.LimitReader(os.Stdin, 32769))
		if err != nil || len(raw) > 32768 || json.Unmarshal(raw, &input) != nil {
			fail(errors.New("invalid SQLite cell request"))
		}
		if op == "cell" {
			cell, err := st.Cell(ctx, id, input)
			if err != nil {
				fail(errors.New("unable to read SQLite cell"))
			}
			printJSON(cell)
		} else {
			if err := st.EditCell(ctx, id, input); err != nil {
				fail(errors.New("unable to edit SQLite cell; reload and retry"))
			}
		}
	case "manager-read", "manager-write":
		var input sqlmanager.Request
		raw, err := io.ReadAll(io.LimitReader(os.Stdin, 65537))
		if err != nil || len(raw) > 65536 || json.Unmarshal(raw, &input) != nil {
			fail(errors.New("invalid SQLite manager request"))
		}
		out, err := st.Manager(ctx, id, input, op == "manager-write")
		if err != nil {
			fail(errors.New("SQLite manager operation failed"))
		}
		printJSON(out)
	case "browse":
		input, err := io.ReadAll(io.LimitReader(os.Stdin, 129))
		fail(err)
		result, err := st.Browse(ctx, id, string(input))
		fail(err)
		printJSON(result)
	case "snapshot":
		fail(st.SnapshotTo(ctx, id, os.Stdout))
	case "restore":
		fail(st.RestoreNew(ctx, id, os.Stdin, sqliteMaxImage))
	default:
		fail(errors.New("invalid SQLite worker operation"))
	}
}

func siteSQLiteIDs(s site.Site) ([]string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	cmd, err := sqliteCommand(ctx, s, "list", "")
	if err != nil {
		return nil, err
	}
	raw, err := cmd.Output()
	if err != nil {
		return nil, err
	}
	var ids []string
	if err := json.Unmarshal(raw, &ids); err != nil {
		return nil, err
	}
	if len(ids) > 256 {
		return nil, errors.New("too many SQLite databases")
	}
	seen := map[string]bool{}
	for _, id := range ids {
		if !sqlitefiles.ValidID(id) || seen[id] {
			return nil, errors.New("invalid SQLite list from worker")
		}
		seen[id] = true
	}
	return ids, nil
}

// sqliteArchive writes the site-worker snapshot through gzip into the existing
// root-owned backup directory. No SQLite path controlled by a site is opened
// by this process; MANIFEST is written only after every snapshot succeeds.
func sqliteArchive(s site.Site, dir string) ([]string, error) {
	ids, err := siteSQLiteIDs(s)
	if err != nil {
		return nil, err
	}
	for _, id := range ids {
		if err := archiveSQLiteOne(s, dir, id); err != nil {
			return nil, fmt.Errorf("SQLite %q: %w", id, err)
		}
	}
	return ids, nil
}

type sqliteBoundedWriter struct {
	w    io.Writer
	left int64
}

func (w *sqliteBoundedWriter) Write(p []byte) (int, error) {
	if int64(len(p)) > w.left {
		return 0, errors.New("SQLite snapshot exceeds image limit")
	}
	n, err := w.w.Write(p)
	w.left -= int64(n)
	return n, err
}

func archiveSQLiteOne(s site.Site, dir, id string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Minute)
	defer cancel()
	cmd, err := sqliteCommand(ctx, s, "snapshot", id)
	if err != nil {
		return err
	}
	path := filepath.Join(dir, backup.SQLiteFile(id))
	f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	z := gzip.NewWriter(f)
	cmd.Stdout = &sqliteBoundedWriter{w: z, left: sqliteMaxImage}
	runErr := cmd.Run()
	zipErr := z.Close()
	closeErr := f.Close()
	if err := errors.Join(runErr, zipErr, closeErr); err != nil {
		_ = os.Remove(path)
		return err
	}
	return nil
}

func runSQLite(args []string) {
	if len(args) == 0 {
		fail(errors.New("usage: mpn sqlite <list|create|restore|browse|remove|cell|edit> -site NAME"))
	}
	fs := flag.NewFlagSet("sqlite "+args[0], flag.ExitOnError)
	db := fs.String("db", defaultDB, "panel database path")
	name := fs.String("site", "", "website name")
	id := fs.String("id", "", "database ID")
	as := fs.String("as", "", "restore to a new database ID")
	table := fs.String("table", "", "preview a named ordinary table")
	stamp := fs.String("backup", "latest", "backup stamp")
	apply := fs.Bool("apply", false, "make changes")
	_ = fs.Parse(args[1:])
	requireLinuxRoot()
	if resourceprofile.Detect().Limited() {
		fail(errors.New("managed SQLite unavailable on the minimum resource profile"))
	}
	st := openStore(*db)
	defer st.Close()
	s, err := st.GetSite(*name)
	fail(err)
	switch args[0] {
	case "create", "browse", "remove", "cell", "edit", "manager-read", "manager-write":
		if fi, err := os.Stat(services.SQLiteBinary); err != nil || !fi.Mode().IsRegular() || fi.Mode().Perm()&0111 == 0 {
			fail(errors.New("install SQLite in Services first"))
		}
	}
	switch args[0] {
	case "cell", "edit", "remove", "manager-read", "manager-write":
		if !sqlitefiles.ValidID(*id) {
			fail(errors.New("invalid SQLite database ID"))
		}
		if args[0] != "cell" && args[0] != "manager-read" {
			if !*apply {
				fmt.Println("would change SQLite database; add -apply")
				return
			}
			lock, err := lockBackupSite(s.Name)
			fail(err)
			defer lock.Close()
		}
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		cmd, err := sqliteCommand(ctx, s, args[0], *id)
		fail(err)
		cmd.Env = append(cmd.Env, "GOMEMLIMIT=48MiB", "GOGC=50", "GOMAXPROCS=1")
		if args[0] != "remove" {
			cmd.Stdin = os.Stdin
		}
		cmd.Stdout = os.Stdout
		fail(cmd.Run())
		if args[0] != "cell" && args[0] != "manager-read" && args[0] != "manager-write" {
			fmt.Println("SQLite database updated")
		}
	case "browse":
		if !sqlitefiles.ValidID(*id) || len(*table) > 128 {
			fail(errors.New("invalid SQLite database ID or table"))
		}
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		cmd, err := sqliteCommand(ctx, s, "browse", *id)
		fail(err)
		cmd.Env = append(cmd.Env, "GOMEMLIMIT=48MiB", "GOGC=50", "GOMAXPROCS=1")
		cmd.Stdin = strings.NewReader(*table)
		cmd.Stdout = os.Stdout
		fail(cmd.Run())
	case "list":
		ids, err := siteSQLiteIDs(s)
		fail(err)
		type row struct{ ID, Path string }
		rows := []row{}
		for _, id := range ids {
			path, err := sqlitefiles.WebsitePath(s, id)
			fail(err)
			rows = append(rows, row{id, path})
		}
		printJSON(rows)
	case "create":
		if !sqlitefiles.ValidID(*id) {
			fail(errors.New("invalid SQLite database ID"))
		}
		if !*apply {
			fmt.Println("would create a private SQLite database; add -apply")
			return
		}
		lock, err := lockBackupSite(s.Name)
		fail(err)
		defer lock.Close()
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
		defer cancel()
		cmd, err := sqliteCommand(ctx, s, "create", *id)
		fail(err)
		fail(cmd.Run())
		fmt.Println("created SQLite database", *id)
	case "restore":
		if !sqlitefiles.ValidID(*id) || !sqlitefiles.ValidID(*as) || *id == *as {
			fail(errors.New("choose a valid, NEW SQLite database ID with -as"))
		}
		if !*apply {
			fmt.Println("would restore SQLite to a new database; add -apply")
			return
		}
		lock, err := lockBackupSite(s.Name)
		fail(err)
		defer lock.Close()
		if *stamp == "latest" {
			complete, _ := listStamps(s.Name)
			if len(complete) == 0 {
				fail(errors.New("no finished backup"))
			}
			*stamp = complete[len(complete)-1]
		}
		if !backup.ValidStamp(*stamp) {
			fail(errors.New("invalid backup stamp"))
		}
		key, err := backup.ReadKey(backup.KeyFile)
		fail(err)
		dir := backup.Dir(s.Name, *stamp)
		m, err := backup.VerifyLocal(dir, s.Name, *stamp, false, nil, key, false)
		fail(err)
		if !slices.Contains(m.SQLiteIDs, *id) {
			fail(errors.New("SQLite ID not in the backup"))
		}
		fail(restoreSQLiteOne(s, dir, *id, *as))
		fmt.Println("restored SQLite database to", *as)
	default:
		fail(errors.New("invalid SQLite command"))
	}
}

func restoreSQLiteOne(s site.Site, dir, id, as string) error {
	f, err := os.Open(filepath.Join(dir, backup.SQLiteFile(id)))
	if err != nil {
		return err
	}
	defer f.Close()
	z, err := gzip.NewReader(f)
	if err != nil {
		return err
	}
	defer z.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Minute)
	defer cancel()
	cmd, err := sqliteCommand(ctx, s, "restore", as)
	if err != nil {
		return err
	}
	cmd.Stdin = z
	return cmd.Run()
}
