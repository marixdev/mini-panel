package resourceprofile
import (
	"os"
	"testing"
)

func TestModes(t *testing.T) {
    for _,tc:=range []struct{ram int; mode Mode}{{0,Tiny},{128,Tiny},{190,Tiny},{230,Compact},{256,Compact},{447,Compact},{480,Full},{512,Full},{1024,Full}} {
        if got:=ForRAM(tc.ram); got!=tc.mode { t.Errorf("%d: %v",tc.ram,got) }
    }
    if Tiny.Service("php-8.4") || Tiny.Service("sqlite") || Tiny.Kind("php") || !Tiny.Service("nginx") || !Tiny.Kind("static") { t.Fatal("tiny policy") }
    if !Compact.Service("php-8.4") || !Compact.Service("sqlite") || Compact.Service("mariadb") || Compact.Kind("node") || !Compact.Kind("php") { t.Fatal("compact policy") }
    if !Full.Service("mariadb") || !Full.Kind("node") { t.Fatal("full policy") }
}
func TestCgroup(t *testing.T) {
    files:=map[string]string{"/proc/meminfo":"MemTotal: 8388608 kB\n", "/proc/self/cgroup":"0::/guest\n", "/sys/fs/cgroup/memory.max":"max","/sys/fs/cgroup/guest/memory.max":"134217728"}
    if got:=memoryMiB(func(p string)([]byte,error){return []byte(files[p]),nil}); got!=128 { t.Fatalf("got %d",got) }
}

func TestServiceMemoryIsNotHostRAM(t *testing.T) {
    for _, tc := range []struct {
        name, mem, cg string
        limits map[string]string
        want int
    }{
        {"Debian web", "4194304", "0::/system.slice/mpn-web.service", map[string]string{"/sys/fs/cgroup/system.slice/mpn-web.service/memory.max":"100663296"},4096},
        {"Debian root", "4194304", "0::/system.slice/mpn-root.service", map[string]string{"/sys/fs/cgroup/system.slice/mpn-root.service/memory.max":"67108864"},4096},
        {"EL v1 web", "1048576", "5:memory:/system.slice/mpn-web.service", map[string]string{"/sys/fs/cgroup/memory/system.slice/mpn-web.service/memory.limit_in_bytes":"100663296"},1024},
        {"EL v1 root", "524288", "5:memory:/system.slice/mpn-root.service", map[string]string{"/sys/fs/cgroup/memory/system.slice/mpn-root.service/memory.limit_in_bytes":"67108864"},512},
        {"compact VPS", "262144", "0::/system.slice/mpn-web.service", map[string]string{"/sys/fs/cgroup/system.slice/mpn-web.service/memory.max":"100663296"},256},
        {"tiny VPS", "131072", "0::/system.slice/mpn-root.service", map[string]string{"/sys/fs/cgroup/system.slice/mpn-root.service/memory.max":"67108864"},128},
        {"container ancestor", "8388608", "0::/guest/system.slice/mpn-web.service", map[string]string{"/sys/fs/cgroup/guest/memory.max":"268435456","/sys/fs/cgroup/guest/system.slice/mpn-web.service/memory.max":"100663296"},256},
        {"container namespace root", "8388608", "0::/system.slice/mpn-root.service", map[string]string{"/sys/fs/cgroup/memory.max":"536870912","/sys/fs/cgroup/system.slice/mpn-root.service/memory.max":"67108864"},512},
    } {
        t.Run(tc.name, func(t *testing.T) {
            files := tc.limits
            files["/proc/meminfo"] = "MemTotal: " + tc.mem + " kB\n"
            files["/proc/self/cgroup"] = tc.cg+"\n"
            got := memoryMiB(func(p string)([]byte,error){return []byte(files[p]),nil})
            if got != tc.want || ForRAM(got) != ForRAM(tc.want) { t.Fatalf("got %d (%v), want %d (%v)",got,ForRAM(got),tc.want,ForRAM(tc.want)) }
        })
    }
}

func TestLiveServiceHostRAM(t *testing.T) {
	if os.Getenv("MPN_PROFILE_SERVICE_TEST") != "1" { t.Skip("requires systemd service") }
	if got := RAMMiB(); got < 448 || Detect() != Full { t.Fatalf("systemd service limit mistaken for host RAM: %d MiB", got) }
}
