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
		panic("usage: gullo-lab base|panel /absolute/mpn")
	}
	marker, err := os.ReadFile("/root/mpn-gullo-lab/marker")
	if err != nil || string(marker) != "gullo-openvz-128\n" {
		panic("not the dedicated Gullo lab")
	}
	raw, err := os.ReadFile("/etc/os-release")
	if err != nil {
		panic(err)
	}
	var p installer.Plan
	switch os.Args[1] {
	case "base":
		p, err = installer.BuildAlpineBase(string(raw), "none", "none", tune.New(tune.Input{RAMMB: 128, CPUs: 1}))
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
