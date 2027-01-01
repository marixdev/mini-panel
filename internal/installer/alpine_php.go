package installer

import (
	"fmt"

	"mpn/internal/distro"
	"mpn/internal/tune"
)

// AlpinePHPPlan adds one pinned or native PHP runtime without starting an unused
// FPM master. Site provisioning activates it only when a site needs it.
func AlpinePHPPlan(v string, p tune.Profile) (Plan, error) {
	if distro.AlpineSourcePHP(v) {
		return alpineSourcePHPPlan(v, p)
	}
	if !distro.AlpineNativePHP(v) {
		return nil, fmt.Errorf("unsupported native Alpine PHP version %q", v)
	}
	f := distro.Alpine
	p = p.AlpineLowMemory()
	pkgs := f.PHPPackages(v, alpineNativePHPExtensions(p))
	acts := []Action{
		Run(f.InstallCommand(pkgs...)...),
		WriteFile(f.PHPConfDir(v)+"99-mpn-opcache.ini", p.OpcacheINIFor(v), 0644),
		Run(f.PHPFPMBinary(v), "-t"),
	}
	acts = append(acts, ionCubeStageActions(f, v)...)
	return Plan{{Name: "PHP " + v + " on Alpine", Actions: acts}}, nil
}

// Optional cache clients and extra modules are installed only on the full
// profile; compact hosts retain the previous small PHP runtime.
func alpineNativePHPExtensions(p tune.Profile) []string {
	exts := []string{"cli", "fpm", "mysql", "pgsql", "opcache", "sqlite3", "curl", "mbstring", "xml", "zip", "gd"}
	if !p.Resource.Limited() {
		exts = append(exts, "bcmath", "exif", "ftp", "intl", "soap", "sockets", "redis", "memcached", "session")
	}
	return exts
}
