package main

import (
	"fmt"

	"mpn/internal/monitor"
	"mpn/internal/services"
)

func runAlpineServices(sub, key, action string, asJSON, apply bool) {
	switch sub {
	case "status":
		items := services.AlpineStatus(monitor.OpenRCState)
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
	default:
		fail(fmt.Errorf("Alpine service management currently supports status and control only; install/remove are not ported"))
	}
}
