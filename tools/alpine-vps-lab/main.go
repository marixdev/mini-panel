// Disposable real-VM integration helper; not a supported installer.
package main

import (
	"fmt"
	"os"

	"mpn/internal/executor"
	"mpn/internal/installer"
	"mpn/internal/tune"
)

func main() {
	if len(os.Args) != 3 || os.Geteuid() != 0 {
		panic("usage: alpine-vps-lab <base|panel> <mpn binary>")
	}
	marker, err := os.ReadFile("/etc/mpn-vps-lab")
	if err != nil || string(marker) != "115042217\n" {
		panic("refusing to modify a non-lab machine")
	}
	raw, err := os.ReadFile("/etc/os-release")
	if err != nil {
		panic(err)
	}
	var p installer.Plan
	switch os.Args[1] {
	case "base":
		p, err = installer.BuildAlpineBase(string(raw), "8.4", "mariadb", tune.New(tune.Input{RAMMB: 512, CPUs: 1}))
	case "panel":
		p, err = installer.BuildAlpinePanel(string(raw), os.Args[2])
	default:
		panic("invalid phase")
	}
	if err != nil {
		panic(err)
	}
	if err := executor.Apply(p, &executor.OS{Out: os.Stdout}, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
