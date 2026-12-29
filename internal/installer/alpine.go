package installer

import (
	"fmt"

	"mpn/internal/distro"
	"mpn/internal/tune"
)

// AlpineNginxCandidate is the 1.30.9 stable upgrade candidate. Keep the
// production NginxVersion and its module checksums unchanged until every
// distribution and architecture has matching, verified module artifacts.
const (
	AlpineNginxCandidate = "1.30.9"
	alpineNginxAPKVersion = AlpineNginxCandidate + "-r0"
)

func alpineNginxVersionCheck() Action {
	return Run("sh", "-ec", `v=$(nginx -v 2>&1); case "$v" in "nginx version: nginx/`+AlpineNginxCandidate+`"|"nginx version: nginx/`+AlpineNginxCandidate+` "*) ;; *) echo "unexpected Alpine nginx: $v" >&2; exit 1;; esac`)
}

// BuildAlpineBase is an isolated experimental plan. Do not route the production
// installer through it: the panel, root helper, sites and upgrades are not ported.
func BuildAlpineBase(osRelease, php, engine string, p tune.Profile) (Plan, error) {
	if !distro.ExperimentalAlpine(osRelease) {
		return nil, fmt.Errorf("experimental base plan requires Alpine 3.25")
	}
	platform := distro.DetectFamily(osRelease)
	if p.Resource.Limited() { engine = "none"; if !p.Resource.Kind("php") { php = "none" } }
	small := p.Tier == "small"
	p = p.AlpineLowMemory()
	if !distro.AlpineNativePHP(php) && php != "none" {
		return nil, fmt.Errorf("unsupported experimental Alpine PHP version %q", php)
	}
	if engine != "mariadb" && engine != "none" {
		return nil, fmt.Errorf("unsupported experimental Alpine database %q", engine)
	}

	pkgs := []string{"openrc", "ca-certificates", "curl", "nginx=" + alpineNginxAPKVersion, "nginx-openrc=" + alpineNginxAPKVersion, "nftables"}
	if php != "none" {
		pkgs = append(pkgs, platform.PHPPackages(php, []string{"cli", "fpm", "mysql", "opcache", "sqlite3"})...)
	}
	if engine == "mariadb" {
		pkgs = append(pkgs, platform.DBPackage(engine), "mariadb-client", "mariadb-openrc")
	}
	nginx, err := platformServiceActions(platform, "nginx", "checkconfig", "enable", "start")
	if err != nil {
		return nil, err
	}
	if p.Economy || p.Resource.Limited() {
        // Preserve the package's layout; only change the two existing directives.
        script := fmt.Sprintf("sed -i -E 's/^[[:space:]]*worker_processes[[:space:]]+[^;]+;/worker_processes %d;/;s/^[[:space:]]*worker_connections[[:space:]]+[^;]+;/    worker_connections %d;/' /etc/nginx/nginx.conf", p.NginxWorkers, p.WorkerConnections)
        nginx = append([]Action{Run("sh","-ec",script)},nginx...)
    }
    plan := Plan{
        {"Alpine base packages (firewall not enabled)", []Action{Run(platform.InstallCommand(pkgs...)...), alpineNginxVersionCheck()}},
		{"Nginx on OpenRC", nginx},
	}
	if php != "none" {
		actions, err := platformServiceActions(platform, platform.PHPService(php), "enable", "start")
		if err != nil {
			return nil, err
		}
		plan = append(plan, Step{"PHP " + php + " FPM on OpenRC", append([]Action{
			WriteFile(platform.PHPConfDir(php)+"99-mpn-opcache.ini", p.OpcacheINIFor(php), 0644),
			Run(platform.PHPFPMBinary(php), "-t"),
		}, append(ionCubeStageActions(platform, php), actions...)...)})
	}
	if engine == "mariadb" {
		conf, err := p.DBConf(engine)
		if err != nil {
			return nil, err
		}
		// Alpine ships skip-networking by default. Keep the profile's loopback
		// bind address, but enable TCP for local site accounts.
		conf += "skip-networking=0\n"
		if small && !p.Economy {
			// Bound default storage-engine and metadata caches, not durability settings.
			conf += "aria_pagecache_buffer_size=16M\nkey_buffer_size=8M\ntable_open_cache=256\ntable_definition_cache=256\nthread_cache_size=4\n"
		}
		actions, err := platformServiceActions(platform, platform.DBService(engine), "enable", "start")
		if err != nil {
			return nil, err
		}
		plan = append(plan, Step{"MariaDB on OpenRC", append([]Action{
			WriteFile(platform.DBConfFile(engine), conf, 0644),
			Run("sh", "-ec", "if [ ! -d /var/lib/mysql/mysql ]; then rc-service mariadb setup; fi"),
		}, actions...)})
	}
	return plan, nil
}

func platformServiceActions(f distro.Family, name string, actions ...string) ([]Action, error) {
	var out []Action
	for _, action := range actions {
		args, err := f.ServiceCommand(name, action)
		if err != nil {
			return nil, err
		}
		out = append(out, Run(args...))
	}
	return out, nil
}
