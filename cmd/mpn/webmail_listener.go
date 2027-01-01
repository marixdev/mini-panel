package main

import (
	"context"
	"fmt"
	"net"
	"os"
	"os/exec"
	"os/signal"
	"os/user"
	"strconv"
	"strings"
	"syscall"
	"time"

	"golang.org/x/sys/unix"
	"mpn/internal/mail"
)

// The parent keeps the socket open while the mail app exits on idle. Only
// a new connection launches the pinned binary again, as systemd does on
// Debian/RHEL. Both processes run as the dedicated unprivileged mail user.
func runWebmailListener(args []string) {
	if len(args) != 0 {
		fail(fmt.Errorf("webmail-listen takes no arguments"))
	}
	u, err := user.Lookup(mail.WebmailUser)
	fail(err)
	if os.Geteuid() == 0 || strconv.Itoa(os.Geteuid()) != u.Uid {
		fail(fmt.Errorf("webmail listener must run as %s", mail.WebmailUser))
	}
	l, err := net.ListenTCP("tcp4", &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1), Port: mail.WebmailBackendPort})
	fail(err)
	f, err := l.File()
	fail(err)
	l.Close()
	defer f.Close()
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	poll := []unix.PollFd{{Fd: int32(f.Fd()), Events: unix.POLLIN}}
	for ctx.Err() == nil {
		n, err := unix.Poll(poll, 500)
		if err == unix.EINTR {
			continue
		}
		if err != nil {
			fail(err)
		}
		if n == 0 || poll[0].Revents&unix.POLLIN == 0 {
			continue
		}
		child := exec.CommandContext(ctx, mail.WebmailBinary)
		child.Dir = mail.WebmailDir
		child.ExtraFiles = []*os.File{f}
		for _, env := range os.Environ() {
			if !strings.HasPrefix(env, "LISTEN_FDS=") && !strings.HasPrefix(env, "LISTEN_PID=") {
				child.Env = append(child.Env, env)
			}
		}
		child.Env = append(child.Env, "LISTEN_FDS=1", "LISTEN_PID=0")
		child.Stdout, child.Stderr = os.Stdout, os.Stderr
		if err := child.Run(); err != nil && ctx.Err() == nil {
			fmt.Fprintln(os.Stderr, "webmail child:", err)
			time.Sleep(time.Second)
		}
	}
}
