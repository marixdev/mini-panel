package staticdeploy

import (
	"encoding/hex"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/sys/unix"
)

// Releases manages one site's root-owned deployment directory. Nginx serves
// active/root. All writers serialize activation using the site lock.
type Releases struct {
	dir    string
	limits Limits
}

func Open(dir string, limits Limits) (*Releases, error) {
	if !filepath.IsAbs(dir) || filepath.Clean(dir) == "/" {
		return nil, errors.New("invalid deployment directory")
	}
	for _, sub := range []string{"builds", "activations"} {
		if err := os.MkdirAll(filepath.Join(dir, sub), 0o755); err != nil {
			return nil, err
		}
	}
	return &Releases{dir: dir, limits: limits}, nil
}

func (r *Releases) lock() (*os.File, error) {
	f, err := os.OpenFile(filepath.Join(r.dir, ".lock"), os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return nil, err
	}
	if err := unix.Flock(int(f.Fd()), unix.LOCK_EX); err != nil {
		_ = f.Close()
		return nil, err
	}
	return f, nil
}

// Deploy switches the live release only after a verified build has been staged.
// A retry returns the existing digest without changing which build is live.
func (r *Releases) Deploy(upload io.Reader, expected string) (string, bool, error) {
	lock, err := r.lock()
	if err != nil {
		return "", false, err
	}
	defer lock.Close()

	staging, err := os.MkdirTemp(filepath.Join(r.dir, "builds"), ".staging-*")
	if err != nil {
		return "", false, err
	}
	defer os.RemoveAll(staging)
	digest, err := Stage(upload, staging, expected, r.limits)
	if err != nil {
		return "", false, err
	}
	dest := filepath.Join(r.dir, "builds", digest)
	if _, err = os.Stat(dest); err == nil {
		current, _, stateErr := r.state()
		if stateErr != nil {
			return "", false, stateErr
		}
		if current == "" {
			return digest, false, r.activate(digest, "")
		}
		return digest, true, nil
	} else if !os.IsNotExist(err) {
		return "", false, err
	}
	current, _, err := r.state()
	if err != nil {
		return "", false, err
	}
	if err := os.Chmod(staging, 0o755); err != nil {
		return "", false, err
	}
	if err := os.Rename(staging, dest); err != nil {
		return "", false, err
	}
	if err := r.activate(digest, current); err != nil {
		_ = os.RemoveAll(dest)
		return "", false, err
	}
	return digest, false, nil
}

var ErrNoPrevious = errors.New("no previous release")

func (r *Releases) Rollback() (string, error) {
	lock, err := r.lock()
	if err != nil {
		return "", err
	}
	defer lock.Close()
	current, previous, err := r.state()
	if err != nil {
		return "", err
	}
	if previous == "" {
		return "", ErrNoPrevious
	}
	return previous, r.activate(previous, current)
}

func (r *Releases) Status() (string, string, error) { return r.state() }

func (r *Releases) state() (current, previous string, err error) {
	data, err := os.ReadFile(filepath.Join(r.dir, "active", "state"))
	if os.IsNotExist(err) {
		return "", "", nil
	}
	if err != nil {
		return "", "", err
	}
	current, previous, ok := strings.Cut(string(data), "\n")
	if !ok || !validDigest(current) || (previous != "" && !validDigest(previous)) {
		return "", "", errors.New("invalid active deployment record")
	}
	return current, previous, nil
}

func validDigest(value string) bool {
	data, err := hex.DecodeString(value)
	return err == nil && len(data) == 32
}

func (r *Releases) activate(current, previous string) error {
	build := filepath.Join(r.dir, "builds", current)
	if _, err := os.Stat(filepath.Join(build, "index.html")); err != nil {
		return err
	}
	record, err := os.MkdirTemp(filepath.Join(r.dir, "activations"), "release-*")
	if err != nil {
		return err
	}
	success := false
	defer func() {
		if !success {
			_ = os.RemoveAll(record)
		}
	}()
	if err := os.Chmod(record, 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(record, "state"), []byte(current+"\n"+previous), 0o600); err != nil {
		return err
	}
	if err := os.Symlink(build, filepath.Join(record, "root")); err != nil {
		return err
	}
	// Keep the temporary symlink on the same filesystem as active.
	next := filepath.Join(record, ".activate")
	if err := os.Symlink(record, next); err != nil {
		return err
	}
	if err := os.Rename(next, filepath.Join(r.dir, "active")); err != nil {
		return err
	}
	success = true
	return nil
}
