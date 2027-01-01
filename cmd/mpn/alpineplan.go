package main

import (
	"flag"
	"fmt"
	"mpn/internal/resourceprofile"
	"os"

	"mpn/internal/installer"
	"mpn/internal/tune"
)

// runAlpinePlan is deliberately dry-run only; this is not the supported installer.
func runAlpinePlan(args []string) {
	fs := flag.NewFlagSet("alpine-plan", flag.ExitOnError)
	osr := fs.String("os-release", "/etc/os-release", "path to the Alpine os-release file")
	ram := fs.Int("ram", 512, "RAM in MB (configuration only)")
	cpus := fs.Int("cpus", 1, "CPU count")
	php := fs.String("php", "8.4", "5.6, 7.0–7.4, 8.0–8.5 or none")
	panel := fs.Bool("panel", false, "include the loopback-only experimental panel plan")
	engine := fs.String("engine", "mariadb", "mariadb or none")
	_ = fs.Parse(args)
	if fs.NArg() != 0 || *ram < 1 || *cpus < 1 {
		fail(fmt.Errorf("invalid Alpine plan arguments"))
	}
	raw, err := os.ReadFile(*osr)
	fail(err)
	mode := resourceprofile.ForRAM(*ram)
	if mode.Limited() {
		*engine = "none"
		if mode == resourceprofile.Tiny {
			*php = "none"
		}
	}
	plan, err := installer.BuildAlpineBase(string(raw), *php, *engine, tune.New(tune.Input{RAMMB: *ram, CPUs: *cpus}))
	fail(err)
	if *panel {
		self, err := os.Executable()
		fail(err)
		p, err := installer.BuildAlpinePanel(string(raw), self)
		fail(err)
		plan = append(plan, p...)
	}
	fmt.Println("# Experimental Alpine plan (dry-run only; no installation)")
	fmt.Print(plan)
}
