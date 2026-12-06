package main

import (
	"fmt"
	"os"
	"os/user"
	"path/filepath"
	"strconv"

	"mpn/internal/distro"
)

func prepareACMEWebRoot() error {
	return allowACMETraversal(filepath.Dir(acmeWebRoot), distro.WebUser())
}

// Some installations have a private state directory. Nginx needs to traverse
// it to serve HTTP-01, but does not need to list it or write to it.
func allowACMETraversal(stateDir, workerGroup string) error {
	info, err := os.Lstat(stateDir)
	if os.IsNotExist(err) {
		return nil // The challenge writer will create the missing ancestors.
	}
	if err != nil {
		return err
	}
	if !info.IsDir() {
		return fmt.Errorf("%s is not a directory", stateDir)
	}
	if info.Mode().Perm() != 0o700 {
		return nil
	}

	group, err := user.LookupGroup(workerGroup)
	if err != nil {
		return err
	}
	gid, err := strconv.Atoi(group.Gid)
	if err != nil {
		return err
	}

	dir, err := os.Open(stateDir)
	if err != nil {
		return err
	}
	defer dir.Close()
	if err := dir.Chown(-1, gid); err != nil {
		return err
	}
	return dir.Chmod(0o710)
}
