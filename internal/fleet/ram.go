package fleet

import (
	"bufio"
	"fmt"
	"io"
	"strconv"
	"strings"
)

// HubMinMemKiB is the least MemTotal a machine needs to run the hub. A "2 GB" plan shows about 1.9 GiB, since the kernel keeps a
// part, so the floor is 1.8 GiB.
const HubMinMemKiB = 1800 * 1024

// MemTotalKiB reads MemTotal from /proc/meminfo.
func MemTotalKiB(meminfo io.Reader) (int, error) {
	sc := bufio.NewScanner(meminfo)
	for sc.Scan() {
		f := strings.Fields(sc.Text())
		if len(f) >= 2 && f[0] == "MemTotal:" {
			return strconv.Atoi(f[1])
		}
	}
	return 0, fmt.Errorf("MemTotal not found")
}

// CheckHubMemory refuses a machine too small for the hub.
func CheckHubMemory(meminfo io.Reader) error {
	kib, err := MemTotalKiB(meminfo)
	if err != nil {
		return err
	}
	if kib < HubMinMemKiB {
		return fmt.Errorf("the hub needs a machine with 2 GB of memory; this one has %d MiB", kib/1024)
	}
	return nil
}
