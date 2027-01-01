package main

import (
	"flag"
	"fmt"
	"mpn/internal/resourceprofile"
	"os"
	"os/exec"
	"regexp"
	"runtime"
	"slices"
	"strings"

	"mpn/internal/dbadmin"
	"mpn/internal/distro"
	"mpn/internal/installer"
	"mpn/internal/monitor"
	"mpn/internal/osinfo"
	"mpn/internal/services"
	"mpn/internal/site"
	"mpn/internal/store"
	"mpn/internal/tune"
	"mpn/internal/unit"
)

func servicesUsage() {
	fmt.Fprintln(os.Stderr, "usage: mpn services <status|control|install> [flags]   (add -h for the flags)")
	os.Exit(2)
}

func servicesProbe() services.Probe {
	var sites []site.Site
	if st, err := store.Open(defaultDB); err == nil {
		sites, _ = st.ListSites()
		st.Close()
	}
	return services.Probe{
		Sites: sites,
		State: monitor.SystemdState,
		Node:  site.InstalledNode(unit.NodeRoot),
		Exists: func(p string) bool {
			_, err := os.Stat(p)
			return err == nil
		},
		ReadFile: func(p string) (string, error) {
			b, err := os.ReadFile(p)
			return string(b), err
		},
		Caches:  siteCaches(),
		PGSites: pgSites(),
		Series: func(engine string) []string {
			t, err := thisTarget()
			if err != nil {
				return nil
			}
			return t.Series(engine)
		},
	}
}

// unitOf finds the unit that a service key stands for on this machine, or "".
func unitOf(key string) string {
	if distro.HostFamily() == distro.Alpine {
		name := key
		switch key {
		case services.Postgres:
		case "database":
			name = "mariadb"
		default:
			return ""
		}
		id, _ := monitor.OpenRCState(name)
		return id
	}
	cands, _ := services.Candidates(key)
	for _, u := range cands {
		if id, _ := monitor.SystemdState(u); id != "" {
			return id
		}
	}
	return ""
}

func thisTarget() (osinfo.Target, error) {
	raw, err := os.ReadFile("/etc/os-release")
	if err != nil {
		return osinfo.Target{}, err
	}
	return osinfo.Parse(string(raw))
}

// controlPlan starts, stops, restarts or reloads one unit. nginx is checked first: a restart or reload with a broken
// configuration would leave every website down.
func controlPlan(key, u, action string) installer.Plan {
	var acts []installer.Action
	if u == "nginx.service" {
		acts = append(acts, installer.Run("nginx", "-t"))
		if action == services.Reload {
			acts = append(acts, installer.ReloadNginx())
			return installer.Plan{{Name: action + " " + key, Actions: acts}}
		}
	}
	acts = append(acts, installer.Run("systemctl", action, u))
	return installer.Plan{{Name: action + " " + key, Actions: acts}}
}

// alreadyInstalled says whether key is on the machine. The database browser is not counted: installing it again brings it up to the
// version of this program.
func alreadyInstalled(key string) bool {
	kind, v, versioned := services.InstallVersion(key)
	switch {
	case key == "mariadb" || key == "mysql":
		return unitOf("database") != ""
	case versioned && kind == services.GroupPHP:
		return unitOf(key) != ""
	case versioned && kind == services.GroupNode:
		return slices.Contains(site.InstalledNode(unit.NodeRoot), v)
	case key == services.PhpMyAdmin:
		return fileExists(installer.PMAVersionFile)
	case key == "fail2ban":
		return unitOf("fail2ban") != ""
	case key == services.Postgres:
		return postgresInstalled()
	case key == services.Adminer:
		return fileExists(installer.AdminerVersionFile)
	case key == services.SQLite:
		return fileExists(services.SQLiteBinary)
	case key == services.Redis || key == services.Memcached:
		if distro.HostFamily() == distro.Alpine {
			_, bin, _ := installer.AlpineCachePackage(key)
			return fileExists(bin)
		}
		return slices.ContainsFunc(installer.CacheBinaries(key), fileExists)
	}
	return false
}

// hostProfile sizes the settings of what is installed to this machine, the way a first install does.
func hostProfile() tune.Profile {
	ram := resourceprofile.RAMMiB()
	return tune.New(tune.Input{RAMMB: ram, CPUs: runtime.NumCPU()})
}

// installPlan returns the plan that adds one thing to a machine that is running: the same step a first install would run for it.
func installPlan(key, series string) (installer.Plan, error) {
	t, err := thisTarget()
	if err != nil {
		return nil, err
	}
	if kind, v, ok := services.InstallVersion(key); ok {
		if kind == services.GroupNode {
			return installer.NodePlan(v)
		}
		if db := unitOf("database"); v < "7.4" && (db == "mysql.service" || db == "mysqld.service") {
			// PHP before 7.4 signs in to MySQL 8 only with the old password plugin. It is turned on here when it is not on yet.
			php, err := installer.PHPPlan(installer.Options{Target: t, Profile: hostProfile(), PHPVersions: []string{v}})
			if err != nil || mysqlLegacyAuthOn() {
				return php, err
			}
			series, err := mysqlSeries()
			if err != nil {
				return nil, err
			}
			legacy, err := installer.LegacyAuthPlan(series)
			if err != nil {
				return nil, err
			}
			return append(legacy, php...), nil
		}
		return installer.PHPPlan(installer.Options{Target: t, Profile: hostProfile(), PHPVersions: []string{v}})
	}
	switch key {
	case "mariadb", "mysql":
		return installer.DatabasePlan(installer.Options{Target: t, Profile: hostProfile(), Engine: key, DBSeries: series, PHPVersions: site.InstalledPHP()})
	case services.PhpMyAdmin:
		l := lockedPorts()
		if len(l.Panel) == 0 {
			return nil, fmt.Errorf("the database browser needs the web panel, which is not installed on this machine")
		}
		engine := ""
		switch unitOf("database") {
		case "mariadb.service":
			engine = "mariadb"
		case "":
			return nil, fmt.Errorf("the database browser needs a database server, and there is none on this machine")
		default:
			engine = "mysql"
		}
		return installer.PMAPlan(installer.Options{Target: t, Profile: hostProfile(), Engine: engine, PanelPort: l.Panel[0], PHPVersions: site.InstalledPHP()})
	case services.Postgres:
		return installer.PostgresPlan(installer.Options{Target: t, Profile: hostProfile(), PGSeries: series, PHPVersions: site.InstalledPHP()})
	case services.Adminer:
		l := lockedPorts()
		if len(l.Panel) == 0 {
			return nil, fmt.Errorf("Adminer needs the web panel, which is not installed on this machine")
		}
		if !postgresInstalled() {
			return nil, fmt.Errorf("Adminer needs PostgreSQL, and it is not installed on this machine")
		}
		return installer.AdminerPlan(installer.Options{Target: t, Profile: hostProfile(), PanelPort: panelPortOf(), PHPVersions: site.InstalledPHP()})
	case services.SQLite:
		return installer.SQLitePlan(distro.Current())
	case services.Redis, services.Memcached:
		return installer.CachePlan(key, t, site.InstalledPHP())
	}
	return nil, fmt.Errorf("the panel cannot install %q", key)
}

// pmaFront makes a panel that has a name also serve the database browser under /pma/ of that name.
func pmaFront() error {
	st := openStore(defaultDB)
	defer st.Close()
	return syncFront(st)
}

// withDatabaseBrowser installs phpMyAdmin right after a database server, from the panel or from the command line alike, so the
// Databases tab can open it at once. It is skipped on a machine without the web panel (the browser is reached through it). The
// database server is installed and working already, so a failure here is reported but does not fail the install: phpMyAdmin can be
// installed again later from the Services page.
func withDatabaseBrowser() {
	if len(lockedPorts().Panel) == 0 {
		return
	}
	plan, err := installPlan(services.PhpMyAdmin, "")
	if err == nil {
		err = runPlanQuiet(plan)
	}
	if err == nil {
		err = pmaFront()
	}
	if err != nil {
		fmt.Printf("warning: the database server works, but phpMyAdmin could not be installed: %v\ninstall it again from the Services page\n", err)
		return
	}
	fmt.Println("phpmyadmin is installed")
}

// withAdminer installs Adminer right after PostgreSQL, as withDatabaseBrowser does phpMyAdmin after MariaDB or MySQL. PostgreSQL
// works already, so a failure is reported but does not fail the install.
func withAdminer() {
	if len(lockedPorts().Panel) == 0 || fileExists(installer.AdminerVersionFile) {
		return
	}
	plan, err := installPlan(services.Adminer, "")
	if err == nil {
		err = runPlanQuiet(plan)
	}
	if err == nil {
		err = pmaFront()
	}
	if err != nil {
		fmt.Printf("warning: PostgreSQL works, but Adminer could not be installed: %v\ninstall it again from the Services page\n", err)
		return
	}
	fmt.Println("adminer is installed")
}

// pgSites are the websites with a database on PostgreSQL, each once; nil when the store cannot be read.
func pgSites() []string {
	st, err := store.Open(defaultDB)
	if err != nil {
		return nil
	}
	defer st.Close()
	list, err := st.ListDatabases("")
	if err != nil {
		return nil
	}
	var out []string
	for _, d := range list {
		if d.Engine == dbadmin.EnginePostgres && !slices.Contains(out, d.Site) {
			out = append(out, d.Site)
		}
	}
	return out
}

// siteCaches are the websites that run their own Redis or Memcached, by kind; nil when the store cannot be read.
func siteCaches() map[string][]string {
	st, err := store.Open(defaultDB)
	if err != nil {
		return nil
	}
	defer st.Close()
	list, err := st.ListSiteCaches("")
	if err != nil {
		return nil
	}
	out := map[string][]string{}
	for _, c := range list {
		out[c.Kind] = append(out[c.Kind], c.Site)
	}
	return out
}

// runServices lists what the panel manages, does start/stop/restart/reload on a service, and installs what can be added after the first
// install. The keys come from a fixed list (internal/services).
func runServices(args []string) {
	if len(args) == 0 {
		servicesUsage()
	}
	sub := args[0]
	fs := flag.NewFlagSet("services "+sub, flag.ExitOnError)
	asJSON := fs.Bool("json", false, "status: print JSON")
	key := fs.String("key", "", "the service")
	series := fs.String("series", "", "install of mariadb, mysql or postgresql: the version, such as 11.8, 8.4 or 18; empty means the default")
	action := fs.String("action", "", "control: start, stop, restart or reload")
	apply := fs.Bool("apply", false, "change this machine (Linux, root); otherwise only check")
	_ = fs.Parse(args[1:])
	if *apply && (sub == "install" || (sub == "control" && *action != "stop")) && !resourceprofile.Detect().Service(*key) {
		fail(fmt.Errorf("service unavailable on this memory profile"))
	}

	if distro.HostFamily() == distro.Alpine {
		raw, err := os.ReadFile("/etc/os-release")
		fail(err)
		if !distro.ExperimentalAlpine(string(raw)) {
			fail(fmt.Errorf("experimental service management requires Alpine 3.25"))
		}
		if *series != "" && (sub != "install" || *key != services.Postgres) {
			fail(fmt.Errorf("Alpine -series is only supported for PostgreSQL installation"))
		}
		runAlpineServices(sub, *key, *action, *series, *asJSON, *apply)
		return
	}

	switch sub {
	case "status":
		items := services.Status(servicesProbe())
		if *asJSON {
			printJSON(items)
			return
		}
		for _, it := range items {
			fmt.Printf("%-12s installed=%v state=%s\n", it.Key, it.Installed, it.State)
		}
	case "control":
		fail(services.ValidAction(*key, *action))
		u := unitOf(*key)
		if u == "" {
			fail(fmt.Errorf("%s is not installed on this machine", *key))
		}
		if !*apply {
			fmt.Printf("# checked only. Would %s %s.\n", *action, u)
			return
		}
		requireLinuxRoot()
		fail(runPlanQuiet(controlPlan(*key, u, *action)))
		fmt.Printf("%s: %s done\n", u, *action)
	case "install":
		fail(services.ValidInstall(*key))
		if alreadyInstalled(*key) {
			fail(fmt.Errorf("%s is already installed", *key))
		}
		if *series != "" {
			switch *key {
			case "mariadb", "mysql":
				fail(services.ValidSeries(*series))
			case services.Postgres:
				fail(services.ValidPGSeries(*series))
			default:
				fail(fmt.Errorf("-series applies only to mariadb, mysql and postgresql"))
			}
		}
		plan, err := installPlan(*key, *series)
		fail(err)
		if !*apply {
			fmt.Print(plan)
			return
		}
		requireLinuxRoot()
		legacy := plan[0].Name == installer.LegacyAuthStep
		fail(runPlanQuiet(plan))
		if *key == services.PhpMyAdmin || *key == services.Adminer {
			fail(pmaFront()) // the server block of the panel's name is written again, with /_adminer/ closed
		}
		fmt.Printf("%s is installed\n", *key)
		if legacy {
			fmt.Println(installer.LegacyAuthNote)
		}
		if *key == "mariadb" || *key == "mysql" {
			withDatabaseBrowser()
		}
		if *key == services.Postgres {
			withAdminer()
		}
	case "remove":
		fail(services.ValidRemove(*key))
		if !alreadyInstalled(*key) {
			fail(fmt.Errorf("%s is not installed on this machine", *key))
		}
		plan, err := removePlan(*key)
		fail(err)
		if !*apply {
			fmt.Print(plan)
			return
		}
		requireLinuxRoot()
		fail(runPlanQuiet(plan))
		if *key == services.PhpMyAdmin || *key == services.Postgres {
			fail(pmaFront()) // the /pma/ address of a panel with a name goes too
		}
		fmt.Printf("%s is removed\n", *key)
	default:
		servicesUsage()
	}
}

// removePlan is the removal of key, refused while something depends on it.
func removePlan(key string) (installer.Plan, error) {
	st := openStore(defaultDB)
	sites, err := st.ListSites()
	st.Close()
	if err != nil {
		return nil, err
	}
	if kind, v, ok := services.InstallVersion(key); ok {
		if kind == services.GroupNode {
			return installer.NodeRemovePlan(v, sites)
		}
		if v == "8.3" && fileExists(installer.AdminerVersionFile) {
			return nil, fmt.Errorf("Adminer runs on PHP 8.3; remove Adminer first")
		}
		return installer.PHPRemovePlan(v, sites, fileExists(installer.PMAVersionFile))
	}
	switch key {
	case services.PhpMyAdmin:
		l := lockedPorts()
		port := 2610
		if len(l.Panel) > 0 {
			port = l.Panel[0]
		}
		return installer.PMARemovePlan(port), nil
	case "fail2ban":
		if unitOf("fail2ban") == "" {
			return nil, fmt.Errorf("fail2ban is not installed on this machine")
		}
		return installer.Fail2banRemovePlan(), nil
	case services.Postgres:
		if users := pgSites(); len(users) > 0 {
			return nil, fmt.Errorf("the websites %s have databases on PostgreSQL; remove those databases first", strings.Join(users, ", "))
		}
		v := services.PGVersionOf(unitOf(services.Postgres))
		return installer.PostgresRemovePlan(v, fileExists(installer.AdminerVersionFile))
	case services.Redis, services.Memcached:
		t, err := thisTarget()
		if err != nil {
			return nil, err
		}
		return installer.CacheRemovePlan(key, t, siteCaches()[key])
	}
	return nil, fmt.Errorf("the panel does not remove %q", key)
}

// mysqlSeries is the series of the MySQL that runs here ("8.0" or "8.4"), from what mysqld says of itself.
func mysqlSeries() (string, error) {
	out, err := exec.Command("mysqld", "--version").Output()
	if err != nil {
		return "", fmt.Errorf("cannot tell the version of MySQL: %v", err)
	}
	m := regexp.MustCompile(`Ver ([0-9]+\.[0-9]+)\.`).FindSubmatch(out)
	if m == nil {
		return "", fmt.Errorf("cannot tell the version of MySQL from %q", strings.TrimSpace(string(out)))
	}
	return string(m[1]), nil
}

// mysqlLegacyAuthOn reports whether MySQL lets PHP older than 7.4 sign in: it was installed with old PHP already there (the lines are in
// the tuning), or the plugin was turned on when old PHP was added later.
func mysqlLegacyAuthOn() bool {
	for _, f := range []string{distro.DBConfFile("mysql"), installer.LegacyAuthFile()} {
		if b, err := os.ReadFile(f); err == nil && strings.Contains(string(b), "mysql_native_password") {
			return true
		}
	}
	return false
}
