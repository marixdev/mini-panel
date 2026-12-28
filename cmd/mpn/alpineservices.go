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
		if key != services.SQLite {
			fail(fmt.Errorf("only SQLite installation is ported to experimental Alpine"))
		}
		if fileExists(services.SQLiteBinary) {
			fail(fmt.Errorf("SQLite is already installed"))
		}
		p, err := installer.SQLitePlan(distro.Alpine)
		fail(err)
		if !apply {
			fmt.Print(p)
			return
		}
		requireLinuxRoot()
		fail(runPlanQuiet(p))
		fmt.Println("sqlite is installed")
	default:
		fail(fmt.Errorf("Alpine service management currently supports status, control and SQLite installation only"))
	}
}
