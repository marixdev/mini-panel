package main

import (
	"flag"
	"fmt"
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
	php := fs.String("php", "8.4", "8.4 or none")
	engine := fs.String("engine", "mariadb", "mariadb or none")
	_ = fs.Parse(args)
	if fs.NArg() != 0 || *ram < 1 || *cpus < 1 {
		fail(fmt.Errorf("invalid Alpine plan arguments"))
	}
	raw, err := os.ReadFile(*osr)
	fail(err)
	plan, err := installer.BuildAlpineBase(string(raw), *php, *engine, tune.New(tune.Input{RAMMB: *ram, CPUs: *cpus}))
	fail(err)
	fmt.Println("# Experimental Alpine base plan (dry-run only; no panel installation)")
	fmt.Print(plan)
}
