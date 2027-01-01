package main

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"syscall"
	"time"

	"golang.org/x/sys/unix"

	"mpn/internal/distro"
	"mpn/internal/installer"
)

const uninstallUnit = "mpn-uninstall"

// runUninstall removes Mini Panel and everything it installed (internal/installer/uninstall.go). Without -apply it prints the plan.
// The panel starts it with -detach: the work runs as a transient unit, since it stops the panel and the helper that asked for it.
func runUninstall(args []string) {
	fs := flag.NewFlagSet("uninstall", flag.ExitOnError)
	mode := fs.String("mode", "", "backup: back every website up to /root/mpn-backups-<time> first; all: delete everything")
	confirm := fs.String("confirm", "", "with -apply: the name of this machine (hostname), as a check that it is the right one")
	apply := fs.Bool("apply", false, "remove it from this machine (Linux, root); otherwise only print what would be done")
	detach := fs.Bool("detach", false, "run in the background, writing to "+installer.UninstallLog)
	inherited := fs.Bool("alpine-detached-child", false, "internal OpenRC detached worker")
	_ = fs.Parse(args)
	if !installer.ValidUninstallMode(*mode) {
		fail(errors.New("give -mode backup (back up every website first) or -mode all (delete everything)"))
	}
	dir := "/root/mpn-backups-" + time.Now().Format("20060102-150405")
	alpine := distro.HostFamily() == distro.Alpine
	var plan installer.Plan
	var err error
	if alpine {
		plan, err = installer.AlpineUninstallPlan(*mode, dir)
	} else {
		plan, err = installer.UninstallPlan(*mode, dir, distro.IsEL())
	}
	fail(err)
	if !*apply {
		fmt.Print(plan)
		fmt.Printf("# dry run: nothing was changed. To do it: mpn uninstall -mode %s -confirm %s -apply\n", *mode, hostName())
		return
	}
	requireLinuxRoot()
	if *confirm == "" || *confirm != hostName() {
		fail(fmt.Errorf("-confirm must be the name of this machine, %q", hostName()))
	}
	if alpine {
		if *inherited {
			// FD 3 holds the same exclusive lock acquired by the parent.
			lock := os.NewFile(3, "mpn-uninstall-lock")
			if lock == nil {
				fail(errors.New("missing uninstall lock"))
			}
			defer lock.Close()
			fail(unix.Flock(int(lock.Fd()), unix.LOCK_EX|unix.LOCK_NB))
			time.Sleep(3 * time.Second) // let the web response finish
		} else {
			lock, err := os.OpenFile("/run/mpn-uninstall.lock", os.O_CREATE|os.O_RDWR|unix.O_NOFOLLOW, 0600)
			fail(err)
			defer lock.Close()
			if err := unix.Flock(int(lock.Fd()), unix.LOCK_EX|unix.LOCK_NB); err != nil {
				fail(errors.New("the uninstall is already running"))
			}
			if *detach {
				log, err := os.OpenFile(installer.UninstallLog, os.O_CREATE|os.O_WRONLY|os.O_APPEND|unix.O_NOFOLLOW, 0600)
				fail(err)
				defer log.Close()
				cmd := exec.Command(mpnPath, "uninstall", "-mode", *mode, "-confirm", *confirm, "-apply", "-alpine-detached-child")
				cmd.Stdout, cmd.Stderr = log, log
				cmd.ExtraFiles = []*os.File{lock}
				cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
				fail(cmd.Start())
				fail(cmd.Process.Release())
				fmt.Printf("the uninstall has started in the background; it writes to %s\n", installer.UninstallLog)
				return
			}
		}
	} else if *detach {
		a := []string{"--collect", "--quiet", "--unit=" + uninstallUnit, "--description=mpn: uninstall",
			"-p", "StandardOutput=append:" + installer.UninstallLog, "-p", "StandardError=append:" + installer.UninstallLog,
			mpnPath, "uninstall", "-mode", *mode, "-confirm", *confirm, "-apply"}
		if out, err := exec.Command("systemd-run", a...).CombinedOutput(); err != nil {
			if strings.Contains(string(out), "already") {
				fail(errors.New("the uninstall is already running"))
			}
			fail(fmt.Errorf("could not start the uninstall: %v %s", err, strings.TrimSpace(string(out))))
		}
		fmt.Printf("the uninstall has started in the background; it writes to %s\n", installer.UninstallLog)
		return
	}
	// The program deletes itself last; it was loaded already, so it runs to the end.
	fmt.Printf("mpn uninstall -mode %s, %s\n", *mode, time.Now().Format(time.RFC3339))
	fail(runPlanQuiet(plan))
	fmt.Println("Mini Panel was removed from this machine.")
	if *mode == installer.UninstallBackup {
		fmt.Printf("The backups of the websites, and the key that signs them, are in %s\n", dir)
	}
}

func hostName() string {
	h, _ := os.Hostname()
	return h
}
