package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/exec"
	osuser "os/user"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"golang.org/x/sys/unix"
	"mpn/internal/distro"
	"mpn/internal/installer"
	"mpn/internal/malware"
	"mpn/internal/resourceprofile"
	"mpn/internal/store"
)

const settingMalwareScan = "malware_scan"

const (
	scanService = "mpn-scan.service"
	scanTimer   = "mpn-scan.timer"
	// The scan runs at the lowest priority for the processor and the disk, and may use a quarter of one core, so it never slows a website down.
	scanUnitText = "[Unit]\nDescription=mpn scan of the code of the websites for malware\n\n[Service]\nType=oneshot\nNice=19\nIOSchedulingClass=idle\nCPUQuota=25%\nExecStart=/usr/local/bin/mpn scan run -all -apply\n"
	scanTimerTxt = "[Unit]\nDescription=mpn nightly scan for malware\n\n[Timer]\nOnCalendar=*-*-* 03:30:00\nRandomizedDelaySec=30min\nPersistent=true\n\n[Install]\nWantedBy=timers.target\n"
)

func scanUsage() {
	fmt.Fprintln(os.Stderr, "usage: mpn scan <status|enable|disable|run|ignore> [flags]   (add -h for the flags)")
	os.Exit(2)
}

type scanSite struct {
	Site     string            `json:"site"`
	Scanned  int64             `json:"scanned"` // Unix seconds of the last scan; 0 when the site was never scanned
	Files    int               `json:"files"`
	Findings []malware.Finding `json:"findings"`
}

// scanStatus is the answer of "mpn scan status -json".
type scanStatus struct {
	Installed bool       `json:"installed"` // the yara program is on the machine
	On        bool       `json:"on"`        // the nightly scan is turned on
	Sites     []scanSite `json:"sites"`
}

func currentScan(st *store.Store) scanStatus {
	on, _ := st.Setting(settingMalwareScan, "off")
	s := scanStatus{On: on == "on", Sites: []scanSite{}}
	_, err := exec.LookPath("yara")
	s.Installed = err == nil
	sites, _ := st.ListSites()
	for _, x := range sites {
		if x.Root == "" {
			continue
		}
		state := malware.Load(malware.StateDir, x.Name)
		s.Sites = append(s.Sites, scanSite{Site: x.Name, Scanned: state.Scanned, Files: len(state.Files), Findings: state.Findings()})
	}
	return s
}

// yaraRunner scans the files with the yara program. The names of the files go in a list file, so no name is ever part of a command.
func yaraRunner(paths []string) (map[string][]string, error) {
	list, err := os.CreateTemp(malware.StateDir, "list-*")
	if err != nil {
		return nil, err
	}
	defer os.Remove(list.Name())
	if _, err := list.WriteString(strings.Join(paths, "\n") + "\n"); err != nil {
		list.Close()
		return nil, err
	}
	list.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Minute)
	defer cancel()
	// -w: no warnings; --scan-list: the files are named in the list; -f: fast, stop at the first match of each string.
	out, err := exec.CommandContext(ctx, "yara", "-w", "-f", "--scan-list", malware.RuleFile, list.Name()).Output()
	if err != nil {
		var ee *exec.ExitError
		if errors.As(err, &ee) && len(ee.Stderr) > 0 {
			return nil, fmt.Errorf("yara: %s", strings.TrimSpace(string(ee.Stderr)))
		}
		return nil, fmt.Errorf("yara: %w", err)
	}
	return malware.ParseOutput(string(out)), nil
}

func scanPackages() []string {
	if distro.IsEL() {
		return []string{"epel-release", "yara"}
	}
	return []string{"yara"}
}

func scanEnablePlan() installer.Plan {
	if distro.HostFamily() == distro.Alpine {
		return installer.Plan{{Name: "Alpine YARA and daily scan", Actions: []installer.Action{
			installer.Run("apk", "add", "--no-cache", "yara", "busybox-openrc", "runuser"),
			installer.Run("install", "-d", "-m", "0755", malware.Dir),
			installer.Run("install", "-d", "-m", "0700", malware.StateDir),
			installer.WriteFile(malware.RuleFile, malware.Rules(), 0644),
			installer.Run("yara", "-w", malware.RuleFile, "/dev/null"),
			installer.Run("sh", "-ec", "grep -Eq '^[^#].*run-parts[[:space:]]+/etc/periodic/daily([[:space:]]|$)' /etc/crontabs/root"),
			installer.WriteFile("/etc/periodic/daily/mpn-scan", "#!/bin/sh\nexec nice -n 19 /usr/local/bin/mpn scan run -all -apply\n", 0755),
			installer.Run("rc-update", "add", "crond", "default"), installer.Run("rc-service", "crond", "start"),
		}}}
	}

	return installer.Plan{
		{Name: "yara", Actions: []installer.Action{
			installer.Run("sh", "-c", distro.RefreshScript()+" || true"),
			installer.Run(distro.InstallCommand(scanPackages()...)...),
		}},
		{Name: "malware scan", Actions: []installer.Action{
			installer.Run("install", "-d", "-m", "0755", malware.Dir),
			installer.Run("install", "-d", "-m", "0700", malware.StateDir),
			installer.WriteFile(malware.RuleFile, malware.Rules(), 0o644),
			installer.Run("yara", "-w", malware.RuleFile, "/dev/null"), // the rules must compile with the yara of this machine
			installer.WriteFile("/etc/systemd/system/"+scanService, scanUnitText, 0o644),
			installer.WriteFile("/etc/systemd/system/"+scanTimer, scanTimerTxt, 0o644),
			installer.Run("systemctl", "daemon-reload"),
			installer.Run("systemctl", "enable", "--now", scanTimer),
		}},
	}
}

func scanDisablePlan() installer.Plan {
	if distro.HostFamily() == distro.Alpine {
		return installer.Plan{{Name: "Disable Alpine daily scan", Actions: []installer.Action{installer.Run("rm", "-f", "/etc/periodic/daily/mpn-scan")}}}
	}
	return installer.Plan{{Name: "turn the malware scan off", Actions: []installer.Action{
		installer.Run("sh", "-c", "systemctl disable --now "+scanTimer+" 2>/dev/null || true"),
	}}}
}

// scanSites picks the websites to scan: the one named, or all of them.
func scanSites(st *store.Store, name string, all bool) []string {
	if !all {
		x, err := st.GetSite(name)
		fail(err)
		if x.Root == "" {
			fail(fmt.Errorf("site %q has no files of its own to scan", name))
		}
		return []string{x.Name}
	}
	var out []string
	sites, err := st.ListSites()
	fail(err)
	for _, x := range sites {
		if x.Root != "" {
			out = append(out, x.Name)
		}
	}
	return out
}

// runScan looks for malware in the code of the websites with YARA. It only reports: nothing is deleted or changed in a site.
func runScan(args []string) {
	if len(args) == 0 {
		scanUsage()
	}
	sub := args[0]
	fs := flag.NewFlagSet("scan "+sub, flag.ExitOnError)
	db := fs.String("db", defaultDB, "database path")
	asJSON := fs.Bool("json", false, "status: print JSON")
	siteName := fs.String("site", "", "run, ignore: the site")
	all := fs.Bool("all", false, "run: every site")
	file := fs.String("file", "", "ignore: the file, relative to the web root of the site")
	full := fs.Bool("full", false, "run: read every file again, not only those that are new or changed")
	apply := fs.Bool("apply", false, "change this machine (Linux, root); otherwise only check")
	_ = fs.Parse(args[1:])
	if distro.HostFamily() == distro.Alpine && *apply && sub != "disable" && sub != "status" && resourceprofile.Detect().Limited() {
		fail(fmt.Errorf("malware scan requires the full memory profile"))
	}
	if distro.HostFamily() == distro.Alpine && *apply && sub != "status" {
		requireLinuxRoot()
		lock, err := alpineScanLock()
		fail(err)
		defer lock.Close()
	}
	st := openStore(*db)
	defer st.Close()

	switch sub {
	case "status":
		s := currentScan(st)
		if *asJSON {
			printJSON(s)
			return
		}
		fmt.Printf("yara installed %v, nightly scan %v\n", s.Installed, s.On)
		for _, x := range s.Sites {
			fmt.Printf("%s\t%d files\t%d findings\n", x.Site, x.Files, len(x.Findings))
		}
	case "enable":
		if !*apply {
			fmt.Println("# checked only. Would install yara and scan the code of the websites every night.")
			return
		}
		requireLinuxRoot()
		fail(runPlanQuiet(scanEnablePlan()))
		fail(st.SetSetting(settingMalwareScan, "on"))
		fmt.Println("the malware scan is on; it runs every night, and Scan now runs it at once")
	case "disable":
		if !*apply {
			fmt.Println("# checked only. Would stop the nightly scan.")
			return
		}
		requireLinuxRoot()
		fail(runPlanQuiet(scanDisablePlan()))
		fail(st.SetSetting(settingMalwareScan, "off"))
		fmt.Println("the nightly malware scan is off")
	case "run":
		names := scanSites(st, *siteName, *all)
		if !*apply {
			fmt.Printf("# checked only. Would scan %d site(s) with yara.\n", len(names))
			return
		}
		requireLinuxRoot()
		if _, err := exec.LookPath("yara"); err != nil || !fileExists(malware.RuleFile) {
			fail(errors.New("the malware scan is not turned on; turn it on first (mpn scan enable -apply)"))
		}
		fail(os.MkdirAll(malware.StateDir, 0o700))
		failed := false
		for _, n := range names {
			x, err := st.GetSite(n)
			fail(err)
			state := malware.Load(malware.StateDir, n)
			if *full {
				state.Files = map[string]malware.Entry{}
			}
			runner := yaraRunner
			if distro.HostFamily() == distro.Alpine {
				runner = alpineYaraRunner(x.User)
			}
			read, err := malware.Scan(filepath.Clean(x.Root), &state, runner, time.Now().Unix())
			if err != nil {
				fmt.Fprintf(os.Stderr, "%s: %v\n", n, err)
				failed = true
				continue
			}
			fail(malware.Save(malware.StateDir, n, state))
			fmt.Printf("%s: %d files read, %d found\n", n, read, len(state.Findings()))
		}
		if failed {
			os.Exit(1)
		}
	case "ignore":
		fail(malware.ValidRel(*file))
		x, err := st.GetSite(*siteName)
		fail(err)
		if !*apply {
			fmt.Printf("# checked only. Would stop reporting %s of %s.\n", *file, x.Name)
			return
		}
		requireLinuxRoot()
		state := malware.Load(malware.StateDir, x.Name)
		if e, ok := state.Files[*file]; !ok || len(e.R) == 0 {
			fail(fmt.Errorf("%s is not among the findings of %s", *file, x.Name))
		}
		state.AddIgnore(*file)
		fail(malware.Save(malware.StateDir, x.Name, state))
		fmt.Printf("%s is no longer reported\n", *file)
	default:
		scanUsage()
	}
}

func alpineScanLock() (*os.File, error) {
	fd, err := unix.Open("/run/mpn-scan.lock", unix.O_CREAT|unix.O_RDWR|unix.O_CLOEXEC|unix.O_NOFOLLOW, 0600)
	if err != nil {
		return nil, err
	}
	f := os.NewFile(uintptr(fd), "mpn-scan.lock")
	if err = unix.Flock(fd, unix.LOCK_EX|unix.LOCK_NB); err != nil {
		f.Close()
		return nil, fmt.Errorf("another malware scan or configuration change is in progress")
	}
	return f, nil
}

// Run the parser as the site's Unix account, not root, and limit it to one
// thread. A site can rename files during scanning, but cannot make YARA read
// root-only files. Root-owned group-readable temporary input files avoid shell parsing and user modification.
func alpineYaraRunner(user string) malware.Runner {
	return func(paths []string) (map[string][]string, error) {
		account, err := osuser.Lookup(user)
		if err != nil {
			return nil, err
		}
		uid, err := strconv.Atoi(account.Uid)
		if err != nil || uid <= 0 {
			return nil, fmt.Errorf("invalid site scan account")
		}
		gid, err := strconv.Atoi(account.Gid)
		if err != nil || gid <= 0 {
			return nil, fmt.Errorf("invalid site scan group")
		}
		dir, err := os.MkdirTemp("/run", "mpn-yara-")
		if err != nil {
			return nil, err
		}
		defer os.RemoveAll(dir)
		if err = os.Chown(dir, 0, gid); err != nil {
			return nil, err
		}
		if err = os.Chmod(dir, 0750); err != nil {
			return nil, err
		}
		list, rules := filepath.Join(dir, "files"), filepath.Join(dir, "rules.yar")
		for path, content := range map[string]string{list: strings.Join(paths, "\n") + "\n", rules: malware.Rules()} {
			if err = os.WriteFile(path, []byte(content), 0640); err != nil {
				return nil, err
			}
			if err = os.Chown(path, 0, gid); err != nil {
				return nil, err
			}
		}
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
		defer cancel()
		cmd := exec.CommandContext(ctx, "runuser", "-u", user, "--", "nice", "-n", "19", "yara", "-w", "-f", "-p", "1", "-a", "60", "--scan-list", rules, list)
		out, err := cmd.Output()
		if err != nil {
			var ee *exec.ExitError
			if errors.As(err, &ee) {
				return nil, fmt.Errorf("site YARA scan: %s", strings.TrimSpace(string(ee.Stderr)))
			}
			return nil, fmt.Errorf("site YARA scan: %w", err)
		}
		return malware.ParseOutput(string(out)), nil
	}
}
