package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"syscall"

	"golang.org/x/sys/unix"
	"mpn/internal/cloudsync"
)

const cloudHelperPath = "/usr/local/bin/mpn-cloud"
const cloudInheritedLock = "MPN_CLOUD_LOCK_FD"

func cloudHelperAvailable() bool {
	fi, err := os.Lstat(cloudHelperPath)
	if err != nil || !fi.Mode().IsRegular() || fi.Mode().Perm()&0022 != 0 || fi.Mode().Perm()&0111 == 0 {
		return false
	}
	st, ok := fi.Sys().(*syscall.Stat_t)
	return ok && st.Uid == 0
}

// Reserve the transfer before spawning a detached process. The child inherits
// the same flock descriptor, so there is no PID-file race or launch window.
func startAlpineCloud(lock *cloudsync.Lock, args ...string) error {
	if !cloudHelperAvailable() {
		return errors.New("cloud helper is not installed")
	}
	null, err := os.OpenFile(os.DevNull, os.O_RDWR, 0)
	if err != nil {
		return err
	}
	defer null.Close()
	cmd := exec.Command(cloudHelperPath, append([]string{"cloud"}, args...)...)
	cmd.Dir = "/"
	cmd.Env = []string{"PATH=/usr/sbin:/usr/bin:/sbin:/bin", "HOME=/root", "LANG=C", "GOMEMLIMIT=96MiB", "GOGC=40", "GOMAXPROCS=1", cloudInheritedLock + "=3"}
	cmd.Stdin, cmd.Stdout, cmd.Stderr = null, null, null
	cmd.ExtraFiles = []*os.File{lock.File()}
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	if err := cmd.Start(); err != nil {
		return err
	}
	// The started process has a duplicate of the parent's lock descriptor.
	// It has no RPC pipe to keep open and owns its lifetime.
	_ = cmd.Process.Release()
	return nil
}

func cloudTransferLock() (*cloudsync.Lock, error) {
	if v := os.Getenv(cloudInheritedLock); v != "" {
		if v != "3" || os.Geteuid() != 0 {
			return nil, fmt.Errorf("invalid cloud transfer descriptor")
		}
		f := os.NewFile(3, "cloud-transfer")
		lock, err := cloudsync.AdoptLock(cloudsync.LockFile, f)
		if err != nil {
			return nil, err
		}
		_ = os.Unsetenv(cloudInheritedLock)
		_ = unix.Setpriority(unix.PRIO_PROCESS, 0, 10)
		return lock, nil
	}
	return cloudsync.TakeLock(cloudsync.LockFile, processAlive)
}
