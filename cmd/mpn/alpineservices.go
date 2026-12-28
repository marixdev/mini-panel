package main

import (
	"fmt"

	"mpn/internal/distro"
	"mpn/internal/installer"
	"mpn/internal/monitor"
	"mpn/internal/services"
)

func runAlpineServices(sub, key, action string, asJSON, apply bool) {
	switch sub {
	case "status":
		items := append(services.AlpineStatus(monitor.OpenRCState), services.SQLiteStatus(fileExists))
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
			fail(fmt.Errorf("only SQLite and native PHP 8.3–8.5 installation are ported to experimental Alpine"))
		}
		fail(err)
		if !apply {
			fmt.Print(p)
			return
		}
		requireLinuxRoot()
		fail(runPlanQuiet(p))
		fmt.Printf("%s is installed\n", key)
	default:
		fail(fmt.Errorf("Alpine service management currently supports status, control and native PHP/SQLite installation only"))
	}
}
