package main

import (
	"fmt"
	"slices"

	"mpn/internal/distro"
	"mpn/internal/installer"
	"mpn/internal/monitor"
	"mpn/internal/services"
	"mpn/internal/site"
	"mpn/internal/unit"
)

func runAlpineServices(sub, key, action, series string, asJSON, apply bool) {
	switch sub {
	case "status":
		items := append(services.AlpineStatus(monitor.OpenRCState), services.SQLiteStatus(fileExists))
		st := openStore(defaultDB)
		sites, err := st.ListSites()
		st.Close()
		fail(err)
		items = append(items, services.AlpineRuntimeStatus(site.InstalledNode(unit.NodeRoot), site.ManagedNodeVersions(unit.NodeRoot), site.SystemPython(), sites)...)
		if asJSON {
			printJSON(items)
			return
		}
		for _, it := range items {
			fmt.Printf("%-12s installed=%v state=%s\n", it.Key, it.Installed, it.State)
		}
	case "control":
		p, err := services.AlpineControl(key, action, monitor.OpenRCState)
		fail(err)
		if !apply {
			fmt.Print(p)
			return
		}
		requireLinuxRoot()
		fail(runPlanQuiet(p))
		fmt.Printf("%s: %s done\n", key, action)
	case "install":
		var p installer.Plan
		var err error
		kind, v, versioned := services.InstallVersion(key)
		switch {
		case key == services.Postgres:
			if postgresInstalled() { fail(fmt.Errorf("PostgreSQL is already installed")) }
			p, err = installer.AlpinePostgresPlan(series, hostProfile())
		case versioned && kind == services.GroupNode:
			if slices.Contains(site.ManagedNodeVersions(unit.NodeRoot), v) { fail(fmt.Errorf("Node.js %s is already installed", v)) }
			p, err = installer.AlpineNodePlan(v)
		case key == services.Python:
			if fileExists("/usr/bin/python3") { fail(fmt.Errorf("a native Python runtime is already installed")) }
			p, err = installer.AlpineRuntimePlan("python", installer.AlpinePythonMinor)
		case key == services.SQLite:
			if fileExists(services.SQLiteBinary) {
				fail(fmt.Errorf("SQLite is already installed"))
			}
			p, err = installer.SQLitePlan(distro.Alpine)
		case versioned && kind == services.GroupPHP && distro.AlpinePHP(v):
			if fileExists(distro.Alpine.PHPFPMBinary(v)) {
				fail(fmt.Errorf("PHP %s is already installed", v))
			}
			p, err = installer.AlpinePHPPlan(v, hostProfile())
		default:
			fail(fmt.Errorf("service installation is unavailable on Alpine"))
		}
		fail(err)
		if !apply {
			fmt.Print(p)
			return
		}
		requireLinuxRoot()
		fail(runPlanQuiet(p))
		fmt.Printf("%s is installed\n", key)
	case "remove":
		kind, v, ok := services.InstallVersion(key)
		if !ok || kind != services.GroupNode { fail(fmt.Errorf("service removal is unavailable on Alpine")) }
		st := openStore(defaultDB)
		sites, err := st.ListSites()
		st.Close()
		fail(err)
		p, err := installer.NodeRemovePlan(v, sites)
		fail(err)
		if !apply { fmt.Print(p); return }
		requireLinuxRoot()
		fail(runPlanQuiet(p))
		fmt.Printf("Node.js %s removed\n", v)
	default:
		fail(fmt.Errorf("unsupported Alpine service operation"))
	}
}
