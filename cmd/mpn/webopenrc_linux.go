//go:build linux

package main

import (
	"errors"
	"fmt"
	"net"
	"os"
	"os/user"
	"runtime"
	"strconv"
	"syscall"
	"time"

	"golang.org/x/sys/unix"
	"mpn/internal/distro"
	"mpn/internal/installer"
)

// webOpenRC passes a root-created Unix listener to the unprivileged web process.
// The root-owned directory prevents other accounts from replacing the socket.
// The supervised process then drops credentials and execs mpn.
func webOpenRC() error {
	raw, err := os.ReadFile("/etc/os-release")
	if err != nil || !distro.ExperimentalAlpine(string(raw)) || os.Geteuid() != 0 {
		return errors.New("web openrc requires root on experimental Alpine 3.25")
	}
	u, err := user.Lookup("mpn-web")
	if err != nil {
		return err
	}
	uid, err := strconv.Atoi(u.Uid)
	if err != nil || uid <= 0 {
		return errors.New("invalid web uid")
	}
	gid, err := strconv.Atoi(u.Gid)
	if err != nil || gid <= 0 {
		return errors.New("invalid web gid")
	}
	g, err := user.LookupGroup(installer.FrontGroup)
	if err != nil {
		return err
	}
	front, err := strconv.Atoi(g.Gid)
	if err != nil || front <= 0 || front == gid {
		return errors.New("invalid front gid")
	}
	dir, path := installer.PanelSocketDir, installer.PanelSocket
	syscall.Umask(0022)
	if err := os.Mkdir(dir, 0755); err != nil && !os.IsExist(err) {
		return err
	}
	fi, err := os.Lstat(dir)
	if err != nil {
		return err
	}
	st, ok := fi.Sys().(*syscall.Stat_t)
	if !ok || !fi.IsDir() || st.Uid != 0 || st.Gid != 0 || fi.Mode().Perm() != 0755 {
		return errors.New("unsafe panel socket directory")
	}
	if fi, err = os.Lstat(path); err == nil {
		st, ok = fi.Sys().(*syscall.Stat_t)
		if !ok || fi.Mode()&os.ModeSocket == 0 || st.Uid != 0 {
			return errors.New("unsafe existing panel socket")
		}
		c, err := net.DialTimeout("unix", path, time.Second)
		if err == nil {
			c.Close()
			return errors.New("panel socket already active")
		}
		if !errors.Is(err, syscall.ECONNREFUSED) {
			return err
		}
		if err := os.Remove(path); err != nil {
			return err
		}
	} else if !os.IsNotExist(err) {
		return err
	}
	syscall.Umask(0077)
	l, err := net.ListenUnix("unix", &net.UnixAddr{Name: path, Net: "unix"})
	if err != nil {
		return err
	}
	defer l.Close()
	if err := os.Chown(path, 0, front); err != nil {
		return err
	}
	if err := os.Chmod(path, 0660); err != nil {
		return err
	}
	f, err := l.File()
	if err != nil {
		return err
	}
	defer f.Close()
	l.SetUnlinkOnClose(false)
	if err := l.Close(); err != nil {
		return err
	}
	// Preserve the actual descriptor rather than overwriting fd 3, which
	// may already belong to Go's runtime poller.
	if _, err := unix.FcntlInt(f.Fd(), unix.F_SETFD, 0); err != nil {
		return err
	}
	// Only grant the two pinned tool groups when their root-managed front is installed.
	args := []string{"/usr/local/bin/mpn", "web", "-listen", "openrc", "-secure", "-trust-proxy", "-ssh", "127.0.0.1:22022"}
	var groups []int
	for _, tool := range []struct{ front, group, flag, port string }{{installer.AlpineAdminerFront, "mpn-adminer", "-adminer-port", "2613"}, {installer.AlpinePMAFront, "mpn-pma", "-pma-port", "2611"}} {
		info, e := os.Lstat(tool.front)
		if os.IsNotExist(e) {
			continue
		}
		if e != nil {
			return e
		}
		stat, ok := info.Sys().(*syscall.Stat_t)
		if !ok || !info.Mode().IsRegular() || stat.Uid != 0 || info.Mode().Perm()&0022 != 0 {
			return errors.New("unsafe browser frontend")
		}
		g, e := user.LookupGroup(tool.group)
		if e != nil {
			return e
		}
		id, e := strconv.Atoi(g.Gid)
		if e != nil || id <= 0 || id == front || id == gid {
			return errors.New("invalid database browser group")
		}
		groups = append(groups, id)
		args = append(args, tool.flag, tool.port)
	}
	runtime.LockOSThread()
	if err := unix.Prctl(unix.PR_SET_NO_NEW_PRIVS, 1, 0, 0, 0); err != nil {
		return err
	}
	// Use Go's all-thread credential wrappers, not raw syscall setuid.
	if err := syscall.Setgroups(groups); err != nil {
		return err
	}
	if err := syscall.Setgid(gid); err != nil {
		return err
	}
	if err := syscall.Setuid(uid); err != nil {
		return err
	}
	syscall.Umask(0077)
	const binary = "/usr/local/bin/mpn"
	env := []string{
		"PATH=/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin",
		"HOME=/var/lib/mpn-web", "LANG=C.UTF-8",
		fmt.Sprintf("LISTEN_PID=%d", os.Getpid()), fmt.Sprintf("MPN_OPENRC_FD=%d", f.Fd()),
	}
	// The root-owned OpenRC launcher supplies these optional runtime tuning values.
	// Preserve only the explicit trusted values through the credential-dropping exec.
	if os.Getenv("GOGC") == "50" && os.Getenv("GOMEMLIMIT") == "48MiB" {
		env = append(env, "GOGC=50", "GOMEMLIMIT=48MiB")
	}
	return syscall.Exec(binary, args, env)
}
