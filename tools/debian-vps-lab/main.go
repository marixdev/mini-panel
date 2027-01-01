// Experimental Debian-only baseline helper. Do not use on production.
package main

import (
	"fmt"
	"mpn/internal/executor"
	"mpn/internal/installer"
	"mpn/internal/osinfo"
	"mpn/internal/tune"
	"os"
)

func main() {
	if len(os.Args) != 3 || os.Geteuid() != 0 {
		panic("usage: debian-vps-lab <base|panel> <mpn binary>")
	}
	marker, err := os.ReadFile("/etc/mpn-vps-lab")
	if err != nil || string(marker) != "115042217\n" {
		panic("refusing non-lab machine")
	}
	raw, err := os.ReadFile("/etc/os-release")
	if err != nil {
		panic(err)
	}
	t, err := osinfo.Parse(string(raw))
	if err != nil || t.ID != "debian" || t.Version != "13" {
		panic("Debian 13 only")
	}
	// Keep the provider's existing swap, omit optional PageSpeed/phpMyAdmin
	// because they're not installed in the Alpine comparison.
	p, err := installer.Build(installer.Options{Target: t, Profile: tune.New(tune.Input{RAMMB: 512, CPUs: 1}), CurrentSwapMB: 1024, Engine: "mariadb", PHPVersions: []string{"8.4"}, SelfPath: os.Args[2], Panel: true, PanelPort: 2610, PMA: false})
	if err != nil {
		panic(err)
	}
	var selected installer.Plan
	for _, step := range p {
		switch os.Args[1] {
		case "base":
			if step.Name != "web panel" && step.Name != "nginx pagespeed" {
				selected = append(selected, step)
			}
		case "panel":
			if step.Name == "web panel" {
				selected = append(selected, step)
			}
		default:
			panic("invalid phase")
		}
	}
	if len(selected) == 0 {
		panic("empty phase")
	}
	if err := executor.Apply(selected, &executor.OS{Out: os.Stdout}, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
