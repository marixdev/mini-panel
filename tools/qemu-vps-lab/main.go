// Disposable QEMU integration helper; never a production installer.
package main

import (
	"fmt"
	"os"

	"mpn/internal/executor"
	"mpn/internal/installer"
	"mpn/internal/resourceprofile"
	"mpn/internal/tune"
)

func main() {
	if len(os.Args) != 2 || os.Geteuid() != 0 {
		panic("usage: qemu-vps-lab <mpn binary>")
	}
	marker, err := os.ReadFile("/root/mpn-vm-lab/marker")
	if err != nil || string(marker) != "mpn-qemu-disposable\n" {
		panic("not a disposable QEMU guest")
	}
	raw, err := os.ReadFile("/etc/os-release")
	if err != nil { panic(err) }
	ram := resourceprofile.RAMMiB()
	mode := resourceprofile.ForRAM(ram)
	if mode == resourceprofile.Tiny || ram < 192 || ram >= 768 { panic(fmt.Sprintf("unexpected guest memory: %d",ram)) }
	engine := "mariadb"
	if mode.Limited() { engine = "none" }
	p, err := installer.BuildAlpineBase(string(raw),"8.4",engine,tune.New(tune.Input{RAMMB:ram,CPUs:1}))
	if err != nil { panic(err) }
	panel, err := installer.BuildAlpinePanel(string(raw),os.Args[1])
	if err != nil { panic(err) }
	if err := executor.Apply(append(p,panel...), &executor.OS{Out:os.Stdout},os.Stdout); err != nil { panic(err) }
}
