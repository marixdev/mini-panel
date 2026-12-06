package installer

import (
	"os"
	"os/exec"
	"runtime"
	"strings"

	"mpn/internal/osinfo"
)

// nginx.org builds its Ubuntu 26.04 (resolute) package for x86-64-v3: its ELF note says "x86 ISA needed: x86-64-v3", so on a CPU
// without AVX2, BMI2, FMA and the rest of that level glibc refuses to start it ("nginx: CPU ISA level is lower than required"). Many
// VPS hosts give their guests an older CPU model. The Ubuntu 24.04 (noble) build of the same version needs only the x86-64 baseline,
// its dependencies are all in 26.04, and the 26.04 modules of mpn-packages load into it, so a 26.04 machine on such a CPU takes that.
const nginxBaselineCodename = "noble"

// x86V3Flags are the /proc/cpuinfo flags of x86-64-v3 (abm is how Linux names LZCNT).
var x86V3Flags = []string{"avx", "avx2", "bmi1", "bmi2", "f16c", "fma", "abm", "movbe", "xsave"}

// cpuHasX86V3 says whether this CPU runs x86-64-v3 code. It is a variable so tests can stand for either CPU.
var cpuHasX86V3 = func() bool {
	// The dynamic loader is the one that refuses the binary, so its own answer comes first.
	for _, ld := range []string{"/lib64/ld-linux-x86-64.so.2", "/usr/lib64/ld-linux-x86-64.so.2"} {
		out, err := exec.Command(ld, "--help").Output()
		if err != nil {
			continue
		}
		for _, line := range strings.Split(string(out), "\n") {
			if strings.HasPrefix(strings.TrimSpace(line), "x86-64-v3 ") {
				return strings.Contains(line, "supported")
			}
		}
	}
	b, err := os.ReadFile("/proc/cpuinfo")
	if err != nil {
		return true
	}
	return cpuinfoHasX86V3(string(b))
}

// cpuinfoHasX86V3 reads the flags of the first CPU in /proc/cpuinfo.
func cpuinfoHasX86V3(cpuinfo string) bool {
	for _, line := range strings.Split(cpuinfo, "\n") {
		k, v, ok := strings.Cut(line, ":")
		if !ok || strings.TrimSpace(k) != "flags" {
			continue
		}
		have := map[string]bool{}
		for _, f := range strings.Fields(v) {
			have[f] = true
		}
		for _, f := range x86V3Flags {
			if !have[f] {
				return false
			}
		}
		return true
	}
	return false
}

// nginxOrgCodename is the codename of the nginx.org package this machine installs: its own, except on Ubuntu 26.04 x86-64 with a
// CPU below x86-64-v3 (see nginxBaselineCodename).
func nginxOrgCodename(t osinfo.Target) string {
	if t.ID == "ubuntu" && t.Codename == "resolute" && runtime.GOARCH == "amd64" && !cpuHasX86V3() {
		return nginxBaselineCodename
	}
	return t.Codename
}
