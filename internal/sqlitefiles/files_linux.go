//go:build linux

// Package sqlitefiles contains the non-root file boundary for future managed
// SQLite databases. SQLite is embedded: a database belongs to the website's
// Unix account, not to a shared SQL server or a global Adminer PHP process.
package sqlitefiles

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"fmt"
	"io"
	"net/url"
	"os"
	"os/user"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"golang.org/x/sys/unix"
	_ "modernc.org/sqlite"
	"mpn/internal/site"
)

var idPattern = regexp.MustCompile(`^[a-z0-9][a-z0-9_]{0,31}$`)

const directory = ".mpn-sqlite"

func ValidID(id string) bool { return idPattern.MatchString(id) }

// Store is a descriptor to a private directory of the *current*, non-root
// UID. The parent home and the database directory are opened without following
// symlinks. No public database path is accepted by any operation.
type Store struct {
	dir *os.File
	uid uint32
}

func OpenSite(s site.Site) (*Store, error) {
	return openSite(s, true)
}

// OpenExistingSite never creates the SQLite directory during backup/list.
func OpenExistingSite(s site.Site) (*Store, error) {
	return openSite(s, false)
}

func openSite(s site.Site, create bool) (*Store, error) {
	if err := s.Validate(); err != nil {
		return nil, err
	}
	u, err := user.Lookup(s.User)
	if err != nil {
		return nil, err
	}
	uid, err := strconv.Atoi(u.Uid)
	if err != nil || uid <= 0 || uid != os.Geteuid() || u.HomeDir != "/home/"+s.User {
		return nil, fmt.Errorf("SQLite operations must run as the website account")
	}
	return openHomeMode(u.HomeDir, create)
}

func openHome(home string) (*Store, error) { return openHomeMode(home, true) }

func openHomeMode(home string, create bool) (*Store, error) {
	if os.Geteuid() == 0 {
		return nil, fmt.Errorf("SQLite file access may not run as root")
	}
	uid := uint32(os.Geteuid())
	flags := unix.O_RDONLY | unix.O_DIRECTORY | unix.O_NOFOLLOW | unix.O_CLOEXEC
	fd, err := unix.Open(home, flags, 0)
	if err != nil {
		return nil, err
	}
	defer unix.Close(fd)
	var st unix.Stat_t
	if err := unix.Fstat(fd, &st); err != nil {
		return nil, err
	}
	if st.Uid != uid || st.Mode&0022 != 0 {
		return nil, fmt.Errorf("unsafe website home")
	}
	if create {
		if err := unix.Mkdirat(fd, directory, 0700); err != nil && err != unix.EEXIST {
			return nil, err
		}
	}
	child, err := unix.Openat(fd, directory, flags, 0)
	if err != nil {
		return nil, err
	}
	if err := unix.Fstat(child, &st); err != nil || st.Uid != uid || st.Mode&0777 != 0700 {
		unix.Close(child)
		return nil, fmt.Errorf("SQLite directory must be owned by the website with mode 0700")
	}
	return &Store{dir: os.NewFile(uintptr(child), directory), uid: uid}, nil
}

func (s *Store) Close() error { return s.dir.Close() }

func (s *Store) path(name string) string {
	// Keep the directory descriptor alive until Close. File identity is also
	// checked around SQL operations because SQLite may canonicalize paths.
	// The actual privilege boundary is the non-root website UID.
	return "/proc/self/fd/" + strconv.FormatUint(uint64(s.dir.Fd()), 10) + "/" + name
}

func (s *Store) check(name string, missingOK bool) (unix.Stat_t, error) {
	var st unix.Stat_t
	err := unix.Fstatat(int(s.dir.Fd()), name, &st, unix.AT_SYMLINK_NOFOLLOW)
	if missingOK && err == unix.ENOENT {
		return st, nil
	}
	if err != nil {
		return st, err
	}
	if st.Mode&unix.S_IFMT != unix.S_IFREG || st.Uid != s.uid || st.Nlink != 1 || st.Mode&0077 != 0 {
		return st, fmt.Errorf("SQLite file must be a private, regular, site-owned file without links")
	}
	return st, nil
}

func (s *Store) exclusive(name string) (unix.Stat_t, error) {
	var st unix.Stat_t
	fd, err := unix.Openat(int(s.dir.Fd()), name, unix.O_CREAT|unix.O_EXCL|unix.O_NOFOLLOW|unix.O_CLOEXEC|unix.O_RDWR, 0600)
	if err != nil {
		return st, err
	}
	defer unix.Close(fd)
	if err := unix.Fchmod(fd, 0600); err != nil {
		return st, err
	}
	err = unix.Fstat(fd, &st)
	return st, err
}

func same(a, b unix.Stat_t) bool { return a.Dev == b.Dev && a.Ino == b.Ino }

func (s *Store) removeOurFile(name string, created unix.Stat_t) {
	if st, err := s.check(name, false); err == nil && same(st, created) {
		_ = unix.Unlinkat(int(s.dir.Fd()), name, 0)
	}
}

func dsn(path string, mode string) string {
	u := url.URL{Scheme: "file", Path: path}
	q := url.Values{"mode": {mode}, "_pragma": {"busy_timeout(3000)", "trusted_schema(OFF)"}}
	u.RawQuery = q.Encode()
	return u.String()
}

// Create initializes a private empty database, refusing existing files (even
// dangling symlinks). The SQL contains no user-controlled input.
func (s *Store) Create(ctx context.Context, id string) error {
	if !ValidID(id) {
		return fmt.Errorf("invalid SQLite database ID")
	}
	name := id + ".sqlite3"
	created, err := s.exclusive(name)
	if err != nil {
		return err
	}
	ok := false
	defer func() {
		if !ok {
			s.removeOurFile(name, created)
		}
	}()
	db, err := sql.Open("sqlite", dsn(s.path(name), "rw"))
	if err != nil {
		return err
	}
	_, err = db.ExecContext(ctx, "VACUUM")
	closeErr := db.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	final, err := s.check(name, false)
	if err != nil || !same(final, created) {
		return fmt.Errorf("SQLite database file changed during creation")
	}
	ok = true
	return nil
}

// Snapshot is a SQLite-managed consistent image including committed WAL
// changes. The source is opened read-only; VACUUM INTO writes only a fresh
// private filename, not an arbitrary user-supplied destination. The snapshot
// is not exposed over HTTP and must be streamed under this same UID.
func (s *Store) Snapshot(ctx context.Context, id string) (string, error) {
	if !ValidID(id) {
		return "", fmt.Errorf("invalid SQLite database ID")
	}
	src := id + ".sqlite3"
	initial, err := s.check(src, false)
	if err != nil {
		return "", err
	}
	for _, suffix := range []string{"-wal", "-shm", "-journal"} {
		if _, err := s.check(src+suffix, true); err != nil {
			return "", err
		}
	}
	var nonce [16]byte
	if _, err := rand.Read(nonce[:]); err != nil {
		return "", err
	}
	dest := "snapshot-" + hex.EncodeToString(nonce[:]) + ".sqlite3"
	created, err := s.exclusive(dest)
	if err != nil {
		return "", err
	}
	ok := false
	defer func() {
		if !ok {
			s.removeOurFile(dest, created)
		}
	}()
	db, err := sql.Open("sqlite", dsn(s.path(src), "ro"))
	if err != nil {
		return "", err
	}
	// Bind the generated filename; never concatenate a SQL string containing
	// a filename supplied by the web user.
	_, err = db.ExecContext(ctx, "VACUUM INTO ?", s.path(dest))
	closeErr := db.Close()
	if err != nil {
		return "", err
	}
	if closeErr != nil {
		return "", closeErr
	}
	final, err := s.check(src, false)
	if err != nil || !same(initial, final) {
		return "", fmt.Errorf("SQLite database file changed during snapshot")
	}
	output, err := s.check(dest, false)
	if err != nil || !same(created, output) {
		return "", fmt.Errorf("SQLite snapshot file changed during export")
	}
	ok = true
	return dest, nil
}

// WebsitePath returns the fixed path shown to the site owner. It is never
// used to open an arbitrary user-provided SQLite path.
func WebsitePath(s site.Site, id string) (string, error) {
	if err := s.Validate(); err != nil {
		return "", err
	}
	if !ValidID(id) {
		return "", fmt.Errorf("invalid SQLite database ID")
	}
	return filepath.Join("/home", s.User, directory, id+".sqlite3"), nil
}

// List returns canonical database IDs, not paths or temporary snapshots.
// Refuse unsafe managed files instead of silently omitting them from backups.
func (s *Store) List() ([]string, error) {
	dir, err := os.Open(s.path("."))
	if err != nil {
		return nil, err
	}
	defer dir.Close()
	ids := []string{}
	for {
		entries, err := dir.ReadDir(128)
		for _, entry := range entries {
			id, ok := strings.CutSuffix(entry.Name(), ".sqlite3")
			if !ok || !ValidID(id) {
				continue
			}
			if _, err := s.check(entry.Name(), false); err != nil {
				return nil, fmt.Errorf("database %q: %w", id, err)
			}
			ids = append(ids, id)
			if len(ids) > 256 {
				return nil, fmt.Errorf("too many managed SQLite databases (maximum 256)")
			}
		}
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
	}
	sort.Strings(ids)
	return ids, nil
}

// SnapshotTo streams a consistent SQLite image to an already-open writer
// while remaining under the website UID. The temporary image is removed
// even when the consumer fails. The caller must authenticate the archive.
func (s *Store) SnapshotTo(ctx context.Context, id string, w io.Writer) error {
	name, err := s.Snapshot(ctx, id)
	if err != nil {
		return err
	}
	st, err := s.check(name, false)
	if err != nil {
		return err
	}
	defer s.removeOurFile(name, st)
	fd, err := unix.Openat(int(s.dir.Fd()), name, unix.O_RDONLY|unix.O_NOFOLLOW|unix.O_CLOEXEC|unix.O_NONBLOCK, 0)
	if err != nil {
		return err
	}
	f := os.NewFile(uintptr(fd), name)
	defer f.Close()
	var actual unix.Stat_t
	if err := unix.Fstat(fd, &actual); err != nil || !same(st, actual) || actual.Nlink != 1 || actual.Uid != s.uid || actual.Mode&0077 != 0 || actual.Mode&unix.S_IFMT != unix.S_IFREG {
		return fmt.Errorf("SQLite snapshot changed before streaming")
	}
	_, err = io.Copy(w, contextReader{ctx: ctx, r: f})
	return err
}

type contextReader struct {
	ctx context.Context
	r   io.Reader
}

func (r contextReader) Read(p []byte) (int, error) {
	if err := r.ctx.Err(); err != nil {
		return 0, err
	}
	return r.r.Read(p)
}

// RestoreNew imports an already authenticated, standalone SQLite image into
// a NEW private database. Existing databases and live WAL files are never
// overwritten. maxBytes bounds input; integrity is checked before success.
func (s *Store) RestoreNew(ctx context.Context, id string, r io.Reader, maxBytes int64) error {
	if !ValidID(id) || maxBytes <= 0 || maxBytes == 1<<63-1 {
		return fmt.Errorf("invalid SQLite restore ID or size limit")
	}
	target := id + ".sqlite3"
	for _, suffix := range []string{"-wal", "-shm", "-journal"} {
		var st unix.Stat_t
		if err := unix.Fstatat(int(s.dir.Fd()), target+suffix, &st, unix.AT_SYMLINK_NOFOLLOW); err != unix.ENOENT {
			return fmt.Errorf("SQLite restore destination has existing sidecar or cannot be checked")
		}
	}
	var nonce [16]byte
	if _, err := rand.Read(nonce[:]); err != nil {
		return err
	}
	name := "restore-" + hex.EncodeToString(nonce[:]) + ".sqlite3"
	fd, err := unix.Openat(int(s.dir.Fd()), name, unix.O_CREAT|unix.O_EXCL|unix.O_NOFOLLOW|unix.O_CLOEXEC|unix.O_RDWR, 0600)
	if err != nil {
		return err
	}
	f := os.NewFile(uintptr(fd), name)
	var created unix.Stat_t
	if err := unix.Fstat(fd, &created); err != nil {
		f.Close()
		return err
	}
	ok := false
	defer func() {
		f.Close()
		if !ok {
			s.removeOurFile(name, created)
		}
	}()
	if err := unix.Fchmod(fd, 0600); err != nil {
		return err
	}
	n, err := io.Copy(f, io.LimitReader(contextReader{ctx: ctx, r: r}, maxBytes+1))
	if err != nil {
		return err
	}
	if n < 100 || n > maxBytes {
		return fmt.Errorf("SQLite restore image has invalid size")
	}
	var header [16]byte
	if _, err := f.ReadAt(header[:], 0); err != nil || string(header[:]) != "SQLite format 3\x00" {
		return fmt.Errorf("SQLite restore image has invalid header")
	}
	if err := f.Sync(); err != nil {
		return err
	}
	// immutable avoids creation or interpretation of external journal files.
	uri := dsn(s.path(name), "ro") + "&immutable=1"
	db, err := sql.Open("sqlite", uri)
	if err != nil {
		return err
	}
	var result string
	err = db.QueryRowContext(ctx, "PRAGMA quick_check").Scan(&result)
	closeErr := db.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	if result != "ok" {
		return fmt.Errorf("SQLite restore integrity check failed")
	}
	final, err := s.check(name, false)
	if err != nil || !same(final, created) {
		return fmt.Errorf("SQLite restore destination changed during import")
	}
	// Publish atomically without replacing an existing database.
	for _, suffix := range []string{"-wal", "-shm", "-journal"} {
		var st unix.Stat_t
		if err := unix.Fstatat(int(s.dir.Fd()), target+suffix, &st, unix.AT_SYMLINK_NOFOLLOW); err != unix.ENOENT {
			return fmt.Errorf("SQLite restore destination has existing sidecar or cannot be checked")
		}
	}
	if err := unix.Renameat2(int(s.dir.Fd()), name, int(s.dir.Fd()), target, unix.RENAME_NOREPLACE); err != nil {
		return err
	}
	ok = true
	return s.dir.Sync()
}
