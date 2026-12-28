package resourceprofile
import "testing"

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
