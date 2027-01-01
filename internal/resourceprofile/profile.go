// Package resourceprofile defines the features available on memory-constrained hosts.
package resourceprofile

import (
    "os"
    "strconv"
    "strings"
)

type Mode uint8

const (
    Full Mode = iota
    Tiny
    Compact
)

// ForRAM uses guest-visible MiB, allowing for memory reserved by the kernel.
// 128 MiB guests normally expose under 192 MiB; 256 MiB guests under 448 MiB.
func ForRAM(mib int) Mode {
    switch {
    case mib < 192: return Tiny
    case mib < 448: return Compact
    default: return Full
    }
}

// EconomyRAM reports the tuned 512 MiB band without changing feature availability.
func EconomyRAM(mib int) bool { return mib >= 448 && mib < 768 }

func (m Mode) Limited() bool { return m != Full }
func (m Mode) Service(key string) bool {
    return m == Full || key == "nginx" || (m == Compact && (key == "sqlite" || strings.HasPrefix(key, "php-")))
}
func (m Mode) Kind(kind string) bool {
    return m == Full || kind == "static" || kind == "proxy" || (m == Compact && kind == "php")
}
func (m Mode) Kinds(kinds []string) []string {
    var out []string
    for _, k := range kinds { if m.Kind(k) { out = append(out, k) } }
    return out
}
func Detect() Mode { return ForRAM(RAMMiB()) }

// RAMMiB measures the guest total, not currently free memory or swap.
func RAMMiB() int { return memoryMiB(os.ReadFile) }

func memoryMiB(read func(string) ([]byte,error)) int {
    var total uint64
    raw, _ := read("/proc/meminfo")
    for _, line := range strings.Split(string(raw), "\n") {
        f := strings.Fields(line)
        if len(f) >= 2 && f[0] == "MemTotal:" {
            n, _ := strconv.ParseUint(f[1],10,64)
            total = n / 1024
            break
        }
    }
    // The cgroup of the web/root service caps that individual Go process, not
    // the VPS. Do not use systemd service/session limits for host features.
    // Still respect a container's root or delegated cgroup and its ancestors,
    // including on cgroup v1 hosts (for example EL9).
    paths := []string{"/sys/fs/cgroup/memory.max", "/sys/fs/cgroup/memory/memory.limit_in_bytes"}
    cg, _ := read("/proc/self/cgroup")
    for _, line := range strings.Split(string(cg), "\n") {
        p := strings.SplitN(line, ":", 3)
        if len(p) != 3 || !strings.HasPrefix(p[2], "/") || strings.Contains(p[2], "..") { continue }
        base, file := "", ""
        if p[1] == "" { base, file = "/sys/fs/cgroup", "/memory.max" }
        if strings.Contains(","+p[1]+",", ",memory,") { base, file = "/sys/fs/cgroup/memory", "/memory.limit_in_bytes" }
        if base == "" { continue }
        path := base
        for _, part := range strings.Split(strings.Trim(p[2], "/"), "/") {
            if part == "" { continue }
            path += "/" + part
            // A native systemd slice or a login session is not a VPS limit.
            // Container scopes (docker, libpod, machine, etc.) can be.
            if strings.HasSuffix(part, ".service") || strings.HasPrefix(part, "session-") && strings.HasSuffix(part, ".scope") { break }
            if strings.HasSuffix(part, ".slice") { continue }
            paths = append(paths, path+file)
        }
    }
    for _, path := range paths {
        b, _ := read(path)
        n, err := strconv.ParseUint(strings.TrimSpace(string(b)),10,64)
        if err != nil || n == 0 || n >= 1<<60 { continue }
        mib := n / (1024*1024)
        if mib == 0 { mib = 1 }
        if total == 0 || mib < total { total = mib }
    }
    return int(total)
}
