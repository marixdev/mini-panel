package main

import (
	"errors"
	"flag"
	"fmt"
	"golang.org/x/sys/unix"
	"maps"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"mpn/internal/distro"
	"mpn/internal/installer"
	"mpn/internal/provision"
	"mpn/internal/resourceprofile"
	"mpn/internal/site"
	"mpn/internal/tune"
	"mpn/internal/unit"
)

// iniList collects "-ini name=value" flags.
type iniList []string

func (l *iniList) String() string     { return strings.Join(*l, ",") }
func (l *iniList) Set(v string) error { *l = append(*l, v); return nil }

// siteSet changes the settings of a site that already exists: the web root below htdocs, the PHP version and settings,
// the version, port, start script and memory of a node app, and the address a proxy forwards to. Only the flags that are
// given change anything, and a flag that does not fit the kind of the site is an error rather than ignored.
//
// With -apply the files of the site are made again, and the database is updated only after that worked, so the stored
// settings always describe what is running. If making the files fails, the executor puts back the files it had written.
func siteSet(args []string) {
	fs := flag.NewFlagSet("site set", flag.ExitOnError)
	db := fs.String("db", defaultDB, "database path")
	name := fs.String("name", "", "site name")
	target := fs.String("kind", "", "change the site to a different kind")
	from := fs.String("from-kind", "", "expected current kind")

	rootSub := fs.String("root-sub", "", "web root below htdocs, for example public; empty is htdocs itself")
	backend := fs.String("php-backend", "", "nginx or apache (experimental isolated PHP backend)")
	php := fs.String("php", "", "PHP version, php sites only")
	var ini iniList
	fs.Var(&ini, "ini", "PHP setting as name=value, repeat for several, php sites only")
	iniReset := fs.Bool("ini-reset", false, "forget the PHP settings that were set before, php sites only; with -ini the new ones follow")
	node := fs.String("node", "", "Node.js major version, node sites only")
	python := fs.String("python", "", "Python 3 minor version such as 3.12, python sites only")
	entry := fs.String("entry", "", "start script relative to the root (python also accepts \"-m module\"), node and python sites only")
	port := fs.Int("port", 0, "port of the app, or 0 for a Unix socket, node and python sites only")
	mem := fs.Int("mem", 0, "memory the app may use in MB, 0 for the default, node and python sites only")
	upstream := fs.String("upstream", "", "http(s) URL, proxy sites only")
	apply := fs.Bool("apply", false, "make the changes on this machine (Linux, root); otherwise the plan is only printed")
	r := addRenderFlags(fs)
	_ = fs.Parse(args)
	given := map[string]bool{}
	fs.Visit(func(f *flag.Flag) { given[f.Name] = true })

	if *apply {
		requireLinuxRoot()
		var cpus, swap int
		detectHost(fs, r.ram, &cpus, &swap)
	}
	if *apply {
		if !site.ValidName(*name) {
			fail(errors.New("invalid site name"))
		}
		lock, err := lockSiteSettings(*name)
		fail(err)
		defer lock.Close()
	}
	st := openStore(*db)
	defer st.Close()
	old, err := st.GetSite(*name)
	fail(err)
	cur := old
	cur.PHPIni = maps.Clone(old.PHPIni)
	if *from != "" && *from != string(old.Kind) {
		fail(errors.New("website type changed since the form was opened"))
	}
	changing := *target != ""
	if changing {
		if site.Kind(*target) == old.Kind {
			fail(errors.New("choose a different website type"))
		}
		refuseCustomVhost(old, "changing the website type")
		cur.Kind = site.Kind(*target)
		cur.PHPVersion, cur.PHPBackend, cur.NodeVersion, cur.PyVersion, cur.Entry, cur.Upstream = "", "", "", "", "", ""
		cur.PHPIni, cur.NodePort, cur.MemMB = nil, 0, 0
		cur.PHPExtensions = nil
	}

	onlyFor := func(flagName string, kinds ...site.Kind) {
		if given[flagName] && !slices.Contains(kinds, cur.Kind) {
			names := make([]string, len(kinds))
			for i, k := range kinds {
				names[i] = string(k)
			}
			fail(fmt.Errorf("-%s applies to %s sites only, and site %q is a %s site", flagName, strings.Join(names, " and "), cur.Name, cur.Kind))
		}
	}
	for _, f := range []string{"php", "php-backend", "ini", "ini-reset"} {
		onlyFor(f, site.PHP)
	}
	onlyFor("node", site.Node)
	onlyFor("python", site.Python)
	for _, f := range []string{"entry", "port", "mem"} {
		onlyFor(f, site.Node, site.Python, site.Go)
	}
	onlyFor("upstream", site.Proxy)

	if given["root-sub"] {
		if cur.Kind == site.Proxy {
			fail(fmt.Errorf("a proxy site has no web root"))
		}
		if !site.ValidSubdir(*rootSub) {
			fail(fmt.Errorf("-root-sub %q: use folder names of letters, digits, '.', '_' and '-', separated by '/', none starting with a dot", *rootSub))
		}
		cur.Root = site.RootFor(cur.User, *rootSub)
	}
	if given["php-backend"] {
		cur.PHPBackend = *backend
		refuseCustomVhost(old, "changing the PHP backend")
	}
	if given["php"] {
		if len(cur.PHPExtensions) != 0 && *php != old.PHPVersion {
			fail(errors.New("reset PHP extension overrides before changing PHP version"))
		}
		cur.PHPVersion = *php
	}
	if *iniReset {
		cur.PHPIni = nil
	}
	for _, kv := range ini {
		k, v, ok := strings.Cut(kv, "=")
		if !ok {
			fail(fmt.Errorf("-ini %q: write it as name=value", kv))
		}
		if cur.PHPIni == nil {
			cur.PHPIni = map[string]string{}
		}
		cur.PHPIni[k] = v
	}
	if given["node"] {
		cur.NodeVersion = *node
	}
	if given["python"] {
		cur.PyVersion = *python
	}
	if given["entry"] {
		cur.Entry = *entry
	}
	if changing && *port == 0 && (cur.Kind == site.Go || (distro.IsEL() && (cur.Kind == site.Node || cur.Kind == site.Python))) {
		p, err := st.AllocNodePort(nodePortLo, nodePortHi)
		fail(err)
		*port, given["port"] = p, true
	}
	if given["port"] && *port == 0 && distro.IsEL() {
		fail(errors.New("on the RHEL family an app listens on a port; give -port with a number"))
	}
	if given["port"] && *port == 0 {
		cur.NodePort = 0 // a Unix socket
	} else if given["port"] {
		cur.NodePort = *port
		if f := mpnPortHolder(*port); f != "" {
			fail(fmt.Errorf("port %d is used by the panel (%s); an app needs another port", *port, f))
		}
		if other, err := portHolder(st, cur.Name, *port); err != nil {
			fail(err)
		} else if other != "" {
			fail(fmt.Errorf("port %d is already used by site %q", *port, other))
		}
	}
	if given["mem"] {
		cur.MemMB = *mem
	}
	if given["upstream"] {
		cur.Upstream = *upstream
	}
	fail(cur.Validate())
	if distro.HostFamily() == distro.Alpine {
		fail(provision.AlpineValidate(cur))
		if *apply && cur.Apache() && resourceprofile.Detect().Limited() {
			fail(fmt.Errorf("Apache hybrid requires the full memory profile"))
		}
	}
	if cur.Kind == site.PHP && (changing || cur.PHPVersion != old.PHPVersion) && !slices.Contains(site.InstalledPHP(), cur.PHPVersion) {
		fail(fmt.Errorf("php %s is not installed on this machine; install it first with: mpn plan -php %s -apply", cur.PHPVersion, cur.PHPVersion))
	}
	if cur.Kind == site.Node && (changing || cur.NodeVersion != old.NodeVersion) && !slices.Contains(site.InstalledNode(unit.NodeRoot), cur.NodeVersion) {
		if distro.HostFamily() == distro.Alpine {
			fail(fmt.Errorf("Node.js %s is not installed; install it from Services first", cur.NodeVersion))
		}
		fail(fmt.Errorf("node %s is not installed on this machine; install it first with: mpn plan -node %s -apply", cur.NodeVersion, cur.NodeVersion))
	}
	if cur.Kind == site.Python && (changing || cur.PyVersion != old.PyVersion) && !slices.Contains(site.InstalledPython("/usr/bin"), cur.PyVersion) {
		fail(fmt.Errorf("python %s is not installed on this machine; install the package python%s (and python%s-venv) first", cur.PyVersion, cur.PyVersion, cur.PyVersion))
	}

	if changing && *apply {
		fail(provision.CheckKindEntry(cur))
		if cur.NodePort != 0 && cur.NodePort != old.NodePort {
			listener, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", cur.NodePort))
			if err != nil {
				fail(fmt.Errorf("application port %d is unavailable: %w", cur.NodePort, err))
			}
			fail(listener.Close())
		}
	}
	if old.Apache() && !cur.Apache() {
		fmt.Println("# WARNING: nginx does not read .htaccess; migrate rewrite and access-control rules before switching.")
	}
	options := provision.Options{Profile: tune.New(tune.Input{RAMMB: *r.ram, CPUs: 1}), TLS: *r.tls, CertDir: *r.certDir, NodeMemMB: *r.nodeMem}
	if distro.HostFamily() == distro.Alpine {
		plan, err := provision.AlpineChangePlan(old, cur, options)
		fail(err)
		if !*apply {
			fmt.Print(plan)
			fmt.Println("# dry run: nothing was changed")
			return
		}
		err = runPlanQuiet(plan)
		if err == nil {
			if changing {
				err = st.ChangeSiteKind(cur, old.Kind)
			} else {
				err = st.UpdateSite(cur)
			}
		}
		if err != nil {
			// The executor restores files but services may already have been
			// restarted. Re-apply the still-authoritative stored state.
			recovery, recoveryErr := provision.AlpineChangePlan(cur, old, provision.Options{Profile: options.Profile})
			if recoveryErr == nil {
				recoveryErr = runPlanQuiet(recovery)
			}
			if recoveryErr != nil {
				fail(fmt.Errorf("%w; Alpine runtime recovery failed: %v", err, recoveryErr))
			}
			fail(fmt.Errorf("%w; restored previous Alpine settings", err))
		}
		fmt.Printf("settings of site %q stored on Alpine\n", cur.Name)
		return
	}
	plan, err := provision.ChangePlan(old, cur, options)
	fail(err)
	bg, err := st.BgServices(cur.Name)
	fail(err)
	bgSteps, err := bgVersionPlan(old, cur, bg)
	fail(err)
	plan = append(plan, bgSteps...)
	var recoveryBgSteps installer.Plan
	if changing {
		recoveryBgSteps, err = bgVersionPlan(cur, old, bg)
		fail(err)
	}
	if !*apply {
		fmt.Print(plan)
		fmt.Println("# dry run: nothing was changed. With -apply the files are made and then the settings are stored.")
		return
	}
	if changing {
		// Runtime commands have side effects beyond the executor's file rollback.
		deployUnit := "mpn-deploy-" + old.Name + ".service"
		oldApp := old.Kind == site.Node || old.Kind == site.Python || old.Kind == site.Go
		activeApp := oldApp && out(3*time.Second, "systemctl", "is-active", unit.Name(old)) == "active"
		enabledApp := oldApp && out(3*time.Second, "systemctl", "is-enabled", unit.Name(old)) == "enabled"
		activeDeploy := old.Kind == site.Static && out(3*time.Second, "systemctl", "is-active", deployUnit) == "active"
		enabledDeploy := old.Kind == site.Static && out(3*time.Second, "systemctl", "is-enabled", deployUnit) == "enabled"
		if activeDeploy || enabledDeploy {
			err = exec.Command("systemctl", "disable", "--now", deployUnit).Run()
		}
		if err == nil {
			err = runPlanQuiet(plan)
		}
		if err == nil {
			err = st.ChangeSiteKind(cur, old.Kind)
		}
		if err != nil {
			options.RecoverKind = true
			recovery, restoreErr := provision.ChangePlan(cur, old, options)
			if restoreErr == nil {
				recovery = append(recovery, recoveryBgSteps...)
				restoreErr = runPlanQuiet(recovery)
			}
			if restoreErr == nil && oldApp {
				if !enabledApp {
					restoreErr = exec.Command("systemctl", "disable", unit.Name(old)).Run()
				}
				if !activeApp {
					restoreErr = errors.Join(restoreErr, exec.Command("systemctl", "stop", unit.Name(old)).Run())
				}
			}
			if enabledDeploy {
				restoreErr = errors.Join(restoreErr, exec.Command("systemctl", "enable", deployUnit).Run())
			}
			if activeDeploy {
				restoreErr = errors.Join(restoreErr, exec.Command("systemctl", "start", deployUnit).Run())
			}
			if restoreErr != nil {
				fail(fmt.Errorf("%w; runtime recovery failed: %v", err, restoreErr))
			}
			fail(fmt.Errorf("%w; restored previous website type", err))
		}
		fmt.Printf("website %q changed from %s to %s\n", cur.Name, old.Kind, cur.Kind)
		return
	}
	err = runPlanQuiet(plan)
	if err == nil {
		err = st.UpdateSite(cur)
	}
	if err != nil {
		if old.Apache() || cur.Apache() || old.PHPProfileName() != "" || cur.PHPProfileName() != "" {
			// File rollback alone cannot undo already restarted services. Re-apply the
			// stored state, which remains authoritative until the change succeeds.
			recovery, recoveryErr := provision.ChangePlan(cur, old, provision.Options{Profile: tune.New(tune.Input{RAMMB: *r.ram, CPUs: 1}), TLS: old.TLS, CertDir: *r.certDir, NodeMemMB: *r.nodeMem})
			if recoveryErr == nil {
				recoveryErr = runPlanQuiet(recovery)
			}
			if recoveryErr != nil {
				fail(fmt.Errorf("%w; runtime recovery failed: %v", err, recoveryErr))
			}
		}
		fail(err)
	}
	fmt.Printf("settings of site %q stored\n", cur.Name)
}

// portHolder returns the name of another site that uses the port, or "".
func portHolder(st interface {
	ListSites() ([]site.Site, error)
}, self string, port int) (string, error) {
	all, err := st.ListSites()
	if err != nil {
		return "", err
	}
	for _, s := range all {
		if s.Name != self && (s.Kind == site.Node || s.Kind == site.Python || s.Kind == site.Go) && s.NodePort == port {
			return s.Name, nil
		}
	}
	return "", nil
}

func lockSiteSettings(name string) (*os.File, error) {
	dir := "/run/mpn-site-settings"
	if err := os.MkdirAll(dir, 0700); err != nil {
		return nil, err
	}
	f, err := os.OpenFile(filepath.Join(dir, name+".lock"), os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return nil, err
	}
	if err := unix.Flock(int(f.Fd()), unix.LOCK_EX|unix.LOCK_NB); err != nil {
		f.Close()
		return nil, fmt.Errorf("cannot lock settings for %q: %w", name, err)
	}
	return f, nil
}
