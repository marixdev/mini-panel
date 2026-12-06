package installer

import (
	"runtime"
	"strings"
	"testing"

	"mpn/internal/osinfo"
)

// The other tests expect each system's own nginx.org package, whatever CPU runs them.
func init() { cpuHasX86V3 = func() bool { return true } }

func withX86V3(t *testing.T, v bool) {
	t.Helper()
	old := cpuHasX86V3
	cpuHasX86V3 = func() bool { return v }
	t.Cleanup(func() { cpuHasX86V3 = old })
}

func TestNginxOrgCodenameFollowsTheCPU(t *testing.T) {
	noble := osinfo.Target{ID: "ubuntu", Version: "24.04", Codename: "noble"}
	withX86V3(t, true)
	for _, tg := range []osinfo.Target{resolute, noble, trixie} {
		if got := nginxOrgCodename(tg); got != tg.Codename {
			t.Errorf("%s on an x86-64-v3 CPU: got %q", tg.Codename, got)
		}
	}
	withX86V3(t, false)
	want := "resolute"
	if runtime.GOARCH == "amd64" {
		want = nginxBaselineCodename
	}
	if got := nginxOrgCodename(resolute); got != want {
		t.Errorf("resolute below x86-64-v3: got %q, want %q", got, want)
	}
	for _, tg := range []osinfo.Target{noble, trixie} {
		if got := nginxOrgCodename(tg); got != tg.Codename {
			t.Errorf("%s below x86-64-v3 has a baseline package of its own: got %q", tg.Codename, got)
		}
	}
}

// The report: Ubuntu 26.04 on a VPS whose CPU has no AVX2 stopped at "nginx: CPU ISA level is lower than required".
func TestUbuntu2604BelowX86V3InstallsTheBaselineBuild(t *testing.T) {
	if runtime.GOARCH != "amd64" {
		t.Skip("the fallback is for x86-64")
	}
	withX86V3(t, false)
	var all []string
	for _, a := range nginxInstallActions(resolute) {
		all = append(all, a.Path+" "+a.Content+" "+strings.Join(a.Args, " "))
	}
	s := strings.Join(all, "\n")
	for _, want := range []string{
		"https://nginx.org/packages/ubuntu noble nginx",
		"Pin: version " + NginxVersion + "-1~noble",
		"nginx=" + NginxVersion + "-1~noble",
	} {
		if !strings.Contains(s, want) {
			t.Errorf("missing %q", want)
		}
	}
	if strings.Contains(s, "~resolute") || strings.Contains(s, "ubuntu resolute nginx") {
		t.Error("the x86-64-v3 build of resolute must not be installed on this CPU")
	}
	// The modules stay the 26.04 builds: they need only the baseline and load into the noble nginx of the same version.
	if f := ModuleFile(ModPageSpeed, resolute.Codename, runtime.GOARCH); !strings.Contains(f, "resolute") {
		t.Errorf("module file %q", f)
	}
}

func TestCpuinfoHasX86V3(t *testing.T) {
	epyc := "processor\t: 0\nflags\t\t: fpu sse4_2 avx avx2 bmi1 bmi2 f16c fma abm movbe xsave popcnt\n"
	kvm64 := "processor\t: 0\nflags\t\t: fpu sse sse2 ssse3 sse4_1 sse4_2 popcnt avx xsave\n"
	if !cpuinfoHasX86V3(epyc) {
		t.Error("a CPU with every x86-64-v3 flag")
	}
	if cpuinfoHasX86V3(kvm64) {
		t.Error("a CPU without AVX2")
	}
	if cpuinfoHasX86V3("") {
		t.Error("no flags line")
	}
}
