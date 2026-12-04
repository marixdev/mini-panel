package installer

import (
	"fmt"
	"slices"
	"strings"

	"mpn/internal/distro"
	"mpn/internal/osinfo"
	"mpn/internal/site"
)

// Redis and Memcached, one server per website. The packages bring the programs; their own system-wide servers are switched off, and
// each website that turns its cache on gets a unit of its own that runs the program as the website's account, on a Unix socket in a
// folder only that account may open, with no TCP port, no data on disk, and the memory the person chose. The units sit in the slice
// of the background services (mpn-bg.slice), so the caches count against the same share of the server's memory.

// The kinds of cache.
const (
	CacheRedis     = "redis"
	CacheMemcached = "memcached"
)

// ValidCacheKind reports whether k is a kind of cache the panel runs.
func ValidCacheKind(k string) bool { return k == CacheRedis || k == CacheMemcached }

// Limits of a website's cache, in MB.
const (
	CacheMinMB     = 16
	CacheMaxMB     = 2048
	CacheDefaultMB = 64
)

// ValidCacheMB checks the memory of a cache.
func ValidCacheMB(mb int) error {
	if mb < CacheMinMB || mb > CacheMaxMB {
		return fmt.Errorf("the memory of a cache must be between %d and %d MB", CacheMinMB, CacheMaxMB)
	}
	return nil
}

// redisFlavor is the program that serves Redis on a release: Redis itself, or Valkey on EL10, which ships no Redis.
func redisFlavor(t osinfo.Target) (pkg, bin, unit string) {
	switch {
	case t.EL() && t.Codename == "el10":
		return "valkey", "/usr/bin/valkey-server", "valkey"
	case t.EL():
		return "redis", "/usr/bin/redis-server", "redis"
	}
	return "redis-server", "/usr/bin/redis-server", "redis-server"
}

// CacheBinaries are the programs that tell whether a kind is installed, on any release.
func CacheBinaries(kind string) []string {
	if kind == CacheRedis {
		return []string{"/usr/bin/redis-server", "/usr/bin/valkey-server"}
	}
	return []string{"/usr/bin/memcached"}
}

func cacheBinary(kind string, t osinfo.Target) string {
	if kind == CacheRedis {
		_, bin, _ := redisFlavor(t)
		return bin
	}
	return "/usr/bin/memcached"
}

// CachePlan installs the program of a kind of cache, switches its system-wide server off, and adds the PHP extension of the kind to
// the PHP versions that are installed.
func CachePlan(kind string, t osinfo.Target, phpVersions []string) (Plan, error) {
	var pkg, unit string
	switch kind {
	case CacheRedis:
		pkg, _, unit = redisFlavor(t)
	case CacheMemcached:
		pkg, unit = "memcached", "memcached"
	default:
		return nil, fmt.Errorf("unknown cache %q", kind)
	}
	acts := []Action{}
	if t.EL() {
		acts = append(acts, elEPEL())
	}
	acts = append(acts,
		aptInstall(pkg),
		// Only the websites' own servers run; the one the package starts would listen on a TCP port for every account of the machine.
		Run("sh", "-c", "systemctl disable --now "+unit+" 2>/dev/null || true"),
	)
	plan := Plan{{Name: kind, Actions: acts}}
	ext := map[string]string{CacheRedis: "redis", CacheMemcached: "memcached"}[kind]
	if pa := phpExtActions(phpVersions, ext); len(pa) > 0 {
		plan = append(plan, Step{Name: "PHP extension " + ext, Actions: pa})
	}
	return plan, nil
}

// CacheUnitName is the unit of one website's cache.
func CacheUnitName(kind, siteName string) string { return "mpn-" + kind + "-" + siteName + ".service" }

// CacheSocket is the socket a website's PHP code connects to.
func CacheSocket(kind, siteName string) string {
	return "/run/mpn-" + kind + "/" + siteName + "/" + kind + ".sock"
}

// CacheUnit renders the unit of one website's cache.
func CacheUnit(kind string, s site.Site, mb int, t osinfo.Target) (string, error) {
	if !ValidCacheKind(kind) {
		return "", fmt.Errorf("unknown cache %q", kind)
	}
	if err := s.Validate(); err != nil {
		return "", err
	}
	if err := ValidCacheMB(mb); err != nil {
		return "", err
	}
	sock := CacheSocket(kind, s.Name)
	bin := cacheBinary(kind, t)
	var exec string
	if kind == CacheRedis {
		exec = fmt.Sprintf(`%s --port 0 --unixsocket %s --unixsocketperm 700 --maxmemory %dmb --maxmemory-policy allkeys-lru --save "" --appendonly no --dir /run/mpn-%s/%s --daemonize no --databases 16`,
			bin, sock, mb, kind, s.Name)
	} else {
		exec = fmt.Sprintf("%s -s %s -a 0700 -m %d -c 512", bin, sock, mb)
	}
	label := map[string]string{CacheRedis: "Redis", CacheMemcached: "Memcached"}[kind]
	lines := []string{
		"# Written by mpn.",
		"[Unit]",
		"Description=" + label + " of website " + s.Name + " (Mini Panel)",
		"After=network.target",
		"",
		"[Service]",
		"User=" + s.User,
		"Group=" + s.User,
		// The folder of the socket belongs to the account, mode 0700: no other website, and not nginx, can open it.
		"RuntimeDirectory=mpn-" + kind + "/" + s.Name,
		"RuntimeDirectoryMode=0700",
		"ExecStart=" + exec,
		"Restart=always",
		"RestartSec=3",
		"NoNewPrivileges=yes",
		"PrivateTmp=yes",
		"ProtectSystem=strict",
		"ProtectHome=yes",
		"PrivateNetwork=yes",
		"Slice=mpn-bg.slice",
		// The program's own limit is for the data; the unit's limit leaves room for its own memory beside it.
		fmt.Sprintf("MemoryMax=%dM", mb+mb/4+16),
		"MemorySwapMax=0",
		"",
		"[Install]",
		"WantedBy=multi-user.target",
		"",
	}
	return strings.Join(lines, "\n"), nil
}

// CacheOnPlan writes and starts one website's cache. The program must be installed (CachePlan).
func CacheOnPlan(kind string, s site.Site, mb int, t osinfo.Target) (Plan, error) {
	u, err := CacheUnit(kind, s, mb, t)
	if err != nil {
		return nil, err
	}
	name := CacheUnitName(kind, s.Name)
	bin := cacheBinary(kind, t)
	return Plan{{Name: kind + " for " + s.Name, Actions: []Action{
		Run("sh", "-c", "[ -x "+bin+" ] || { echo '"+kind+" is not installed: install it on the Services page first' >&2; exit 1; }"),
		WriteFile("/etc/systemd/system/"+name, u, 0o644),
		Run("systemctl", "daemon-reload"),
		Run("systemctl", "enable", name),
		Run("systemctl", "restart", name),
	}}}, nil
}

// CacheOffPlan stops and removes one website's cache. Its data is in memory only, so nothing else is left.
func CacheOffPlan(kind, siteName string) (Plan, error) {
	if !ValidCacheKind(kind) || !site.ValidName(siteName) {
		return nil, fmt.Errorf("invalid cache %q of %q", kind, siteName)
	}
	name := CacheUnitName(kind, siteName)
	return Plan{{Name: "remove " + kind + " of " + siteName, Actions: []Action{
		Run("sh", "-c", "systemctl disable --now "+name+" 2>/dev/null || true"),
		Run("rm", "-f", "/etc/systemd/system/"+name),
		Run("systemctl", "daemon-reload"),
	}}}, nil
}

// CacheRemovePlan removes the program of a kind of cache. users are the websites that still run one; none may.
func CacheRemovePlan(kind string, t osinfo.Target, users []string) (Plan, error) {
	if len(users) > 0 {
		return nil, fmt.Errorf("%s runs for the websites %s; turn it off there first", kind, strings.Join(users, ", "))
	}
	var pkgs []string
	switch kind {
	case CacheRedis:
		pkg, _, _ := redisFlavor(t)
		pkgs = []string{pkg}
	case CacheMemcached:
		pkgs = []string{"memcached"}
	default:
		return nil, fmt.Errorf("unknown cache %q", kind)
	}
	return Plan{{Name: "remove " + kind, Actions: []Action{Run(distro.UninstallCommand(pkgs...)...)}}}, nil
}

// phpExtActions installs one extension for each PHP version that has packages (Sury, Remi); PHP 7.0 to 7.3 on EL is built by
// mpn-packages and gets none. A version for which the repository has no such package is skipped with a warning, so one old version
// does not stop the install. A running FPM is reloaded so the extension loads.
func phpExtActions(versions []string, ext string) []Action {
	var acts []Action
	for _, v := range versions {
		if !slices.Contains(site.PHPVersions, v) {
			continue
		}
		pkgs := distro.PHPPackages(v, []string{ext})
		if len(pkgs) == 0 {
			continue
		}
		acts = append(acts, Run("sh", "-c", strings.Join(distro.InstallCommand(pkgs...), " ")+
			" || echo 'warning: PHP "+v+" has no "+ext+" extension in its repository; skipped'\n"+
			"systemctl try-reload-or-restart "+distro.PHPService(v)+" 2>/dev/null || true"))
	}
	return acts
}
