package main

import (
	"fmt"
	"slices"

	"mpn/internal/distro"
	"mpn/internal/installer"
	"mpn/internal/monitor"
	"mpn/internal/provision"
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
		for _, website := range sites {
			if !website.Apache() {
				continue
			}
			name := provision.AlpineApacheService(website)
			id, st := monitor.OpenRCState(name)
			items = append(items, services.Item{Key: name, Label: website.Name, Group: services.GroupApache, Installed: id != "", Unit: id, State: st, Active: st == "active"})
		}
		for _, tool := range []struct{ key, label, front, db string }{{services.Adminer, "Adminer", installer.AlpineAdminerFront, "postgresql"}, {services.PhpMyAdmin, "phpMyAdmin", installer.AlpinePMAFront, "mariadb"}} {
			_, state := monitor.OpenRCState(tool.db)
			on := fileExists(tool.front) && alreadyInstalled(tool.key)
			items = append(items, services.Item{Key: tool.key, Label: tool.label, Group: services.GroupTool, Installed: on, Installable: !on && state == "active"})
		}
		caches := siteCaches()
		for _, kind := range []string{services.Redis, services.Memcached} {
			_, bin, _ := installer.AlpineCachePackage(kind)
			on := fileExists(bin)
			label := "Memcached"
			if kind == services.Redis {
				label = "Redis (Valkey)"
			}
			items = append(items, services.Item{Key: kind, Label: label, Group: services.GroupCache, Installed: on, Installable: !on, Removable: on && caches != nil, UsedBy: caches[kind]})
		}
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
		case key == services.Adminer || key == services.PhpMyAdmin:
			front, db := installer.AlpineAdminerFront, "postgresql"
			if key == services.PhpMyAdmin {
				front, db = installer.AlpinePMAFront, "mariadb"
			}
			if fileExists(front) && alreadyInstalled(key) {
				fail(fmt.Errorf("database browser is already installed"))
			}
			_, state := monitor.OpenRCState(db)
			if state != "active" {
				fail(fmt.Errorf("start the corresponding database first"))
			}
			p, err = installer.AlpineBrowserInstallPlan(key, hostProfile())
		case key == services.Redis || key == services.Memcached:
			if alreadyInstalled(key) {
				fail(fmt.Errorf("cache is already installed"))
			}
			p, err = installer.AlpineCacheInstallPlan(key)
		case key == services.Postgres:
			if postgresInstalled() {
				fail(fmt.Errorf("PostgreSQL is already installed"))
			}
			p, err = installer.AlpinePostgresPlan(series, hostProfile())
		case versioned && kind == services.GroupNode:
			if slices.Contains(site.ManagedNodeVersions(unit.NodeRoot), v) {
				fail(fmt.Errorf("Node.js %s is already installed", v))
			}
			p, err = installer.AlpineNodePlan(v)
		case key == services.Python:
			if fileExists("/usr/bin/python3") {
				fail(fmt.Errorf("a native Python runtime is already installed"))
			}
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
		if key == services.Adminer || key == services.PhpMyAdmin {
			st := openStore(defaultDB)
			defer st.Close()
			fail(mailFirewallReload(st)) // refresh public panel/browser locked ports
		}
		fmt.Printf("%s is installed\n", key)
	case "remove":
		if installer.ValidCacheKind(key) {
			caches := siteCaches()
			if caches == nil {
				fail(fmt.Errorf("cannot verify cache users"))
			}
			p, err := installer.AlpineCacheRemovePlan(key, caches[key])
			fail(err)
			if !apply {
				fmt.Print(p)
				return
			}
			requireLinuxRoot()
			fail(runPlanQuiet(p))
			fmt.Printf("%s removed\n", key)
			return
		}
		kind, v, ok := services.InstallVersion(key)
		if !ok || kind != services.GroupNode {
			fail(fmt.Errorf("service removal is unavailable on Alpine"))
		}
		st := openStore(defaultDB)
		sites, err := st.ListSites()
		st.Close()
		fail(err)
		p, err := installer.NodeRemovePlan(v, sites)
		fail(err)
		if !apply {
			fmt.Print(p)
			return
		}
		requireLinuxRoot()
		fail(runPlanQuiet(p))
		fmt.Printf("Node.js %s removed\n", v)
	default:
		fail(fmt.Errorf("unsupported Alpine service operation"))
	}
}
