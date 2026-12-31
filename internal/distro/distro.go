// Package distro holds the paths, names and commands that differ between the Debian family (Debian, Ubuntu) and the RHEL family
// (AlmaLinux, Rocky Linux, CentOS Stream). Every other package asks this one instead of writing a path of either family itself.
//
// Alpine is recognized by DetectFamily, but the legacy Current path remains unchanged until all installers are ported.
// The family is read once from /etc/os-release when the program starts. A machine whose family cannot be told (a developer's
// laptop, a test) is treated as Debian, which is what the panel was written for first.
package distro

import (
	"os"
	"slices"
	"strings"
	"sync"
)

// Family is the family of the running system.
type Family int

const (
	Debian Family = iota // Debian and Ubuntu
	EL                   // AlmaLinux, Rocky Linux, CentOS Stream
	Alpine               // Alpine OpenRC (experimental; use DetectFamily explicitly)
)

var (
	once    sync.Once
	current Family
)

// Current returns the legacy platform family used by the supported installers.
// Alpine experiments use DetectFamily or HostFamily explicitly until all callers are ported.
func Current() Family {
	once.Do(func() {
		b, err := os.ReadFile("/etc/os-release")
		if err == nil {
			current = FromOSRelease(string(b))
		}
	})
	return current
}

// SetForTest fixes the family for the rest of the process. Tests use it to render the files of the other family.
func SetForTest(f Family) {
	once.Do(func() {})
	current = f
}

// FromOSRelease tells the family from the content of /etc/os-release.
func FromOSRelease(content string) Family {
	for _, line := range strings.Split(content, "\n") {
		k, v, ok := strings.Cut(strings.TrimSpace(line), "=")
		if !ok || k != "ID" {
			continue
		}
		switch strings.Trim(v, `"'`) {
		case "almalinux", "rocky", "centos", "rhel":
			return EL
		}
	}
	return Debian
}

// IsEL reports whether the running system is of the RHEL family.
func IsEL() bool { return Current() == EL }

// ---- the web server ----------------------------------------------------------------------------------------------------------

// WebUser is the account nginx's workers run as, and the group that may read the sites' files.
func WebUser() string { return Current().WebUser() }

func (f Family) WebUser() string {
	if f == EL || f == Alpine {
		return "nginx"
	}
	return "www-data"
}

// LogGroup is the group that may read logs (adm on Debian; root on EL, which has no adm group for logs).
func LogGroup() string { return Current().LogGroup() }

func (f Family) LogGroup() string {
	if f == EL {
		return "root"
	}
	return "adm"
}

// NginxModuleDir is where nginx's dynamic modules are.
func NginxModuleDir() string { return Current().NginxModuleDir() }

func (f Family) NginxModuleDir() string {
	if f == EL {
		return "/usr/lib64/nginx/modules"
	}
	return "/usr/lib/nginx/modules"
}

// ---- PHP ------------------------------------------------------------------------------------------------------------------------
//
// Debian and Ubuntu (Sury): /etc/php/8.4/fpm/pool.d, unit php8.4-fpm, programs /usr/sbin/php-fpm8.4 and /usr/bin/php8.4.
// EL (Remi, PHP 7.4 and newer): /etc/opt/remi/php84/php-fpm.d, unit php84-php-fpm, programs /opt/remi/php84/root/usr/sbin/php-fpm
// and /opt/remi/php84/root/usr/bin/php. EL (built by mpn-packages, PHP 7.0 to 7.3): /opt/mpn/php/7.3/etc/php-fpm.d, unit
// mpn-php73-fpm, programs /opt/mpn/php/7.3/sbin/php-fpm and /opt/mpn/php/7.3/bin/php.

func short(v string) string { return strings.ReplaceAll(v, ".", "") }

// OwnPHP reports whether this PHP version comes from mpn-packages on EL rather than from Remi.
func OwnPHP(v string) bool { return Current().OwnPHP(v) }

func (f Family) OwnPHP(v string) bool { return f == EL && v < "7.4" }

// PHPPoolDir is the folder of the pools of one PHP version, with a trailing slash.
func PHPPoolDir(v string) string { return Current().PHPPoolDir(v) }

func (f Family) PHPPoolDir(v string) string {
	if f == Alpine {
		if AlpineSourcePHP(v) {
			return "/opt/mpn/php/" + v + "/etc/php-fpm.d/"
		}
		return "/etc/php" + short(v) + "/php-fpm.d/"
	}
	switch {
	case f.OwnPHP(v):
		return "/opt/mpn/php/" + v + "/etc/php-fpm.d/"
	case f == EL:
		return "/etc/opt/remi/php" + short(v) + "/php-fpm.d/"
	}
	return "/etc/php/" + v + "/fpm/pool.d/"
}

// PHPConfDir is the folder of the extra settings of the FPM of one version, with a trailing slash.
func PHPConfDir(v string) string { return Current().PHPConfDir(v) }

func (f Family) PHPConfDir(v string) string {
	if f == Alpine {
		if AlpineSourcePHP(v) {
			return "/opt/mpn/php/" + v + "/etc/conf.d/"
		}
		return "/etc/php" + short(v) + "/conf.d/"
	}
	switch {
	case f.OwnPHP(v):
		return "/opt/mpn/php/" + v + "/etc/conf.d/"
	case f == EL:
		return "/etc/opt/remi/php" + short(v) + "/php.d/"
	}
	return "/etc/php/" + v + "/fpm/conf.d/"
}

// PHPDefaultPool is the pool the package installs, which mpn turns off so that only the sites' pools run.
func PHPDefaultPool(v string) string { return PHPPoolDir(v) + "www.conf" }

// PHPService is the service name of the FPM of one version.
func PHPService(v string) string { return Current().PHPService(v) }

func (f Family) PHPService(v string) string {
	if f == Alpine {
		if AlpineSourcePHP(v) {
			return "mpn-php" + short(v) + "-fpm"
		}
		return "php-fpm" + short(v)
	}
	switch {
	case f.OwnPHP(v):
		return "mpn-php" + short(v) + "-fpm"
	case f == EL:
		return "php" + short(v) + "-php-fpm"
	}
	return "php" + v + "-fpm"
}

// PHPFPMBinary is the FPM program of one version.
func PHPFPMBinary(v string) string { return Current().PHPFPMBinary(v) }

func (f Family) PHPFPMBinary(v string) string {
	if f == Alpine {
		if AlpineSourcePHP(v) {
			return "/opt/mpn/php/" + v + "/sbin/php-fpm"
		}
		return "/usr/sbin/php-fpm" + short(v)
	}
	switch {
	case f.OwnPHP(v):
		return "/opt/mpn/php/" + v + "/sbin/php-fpm"
	case f == EL:
		return "/opt/remi/php" + short(v) + "/root/usr/sbin/php-fpm"
	}
	return "/usr/sbin/php-fpm" + v
}

// PHPCLIBinary is the command line program of one version.
func PHPCLIBinary(v string) string { return Current().PHPCLIBinary(v) }

func (f Family) PHPCLIBinary(v string) string {
	if f == Alpine {
		if AlpineSourcePHP(v) {
			return "/opt/mpn/php/" + v + "/bin/php"
		}
		return "/usr/bin/php" + short(v)
	}
	switch {
	case f.OwnPHP(v):
		return "/opt/mpn/php/" + v + "/bin/php"
	case f == EL:
		return "/opt/remi/php" + short(v) + "/root/usr/bin/php"
	}
	return "/usr/bin/php" + v
}

// PHPPackages are the packages of one version with the given extensions ("fpm", "cli", "mysql", ...), in the names of the family.
// On EL, PHP 7.0 to 7.3 are not packages (see OwnPHP); the result is then empty.
func PHPPackages(v string, exts []string) []string { return Current().PHPPackages(v, exts) }

func (f Family) PHPPackages(v string, exts []string) []string {
	if f == Alpine {
		// Do not guess legacy package names or mix Alpine repositories.
		if !AlpineNativePHP(v) {
			return nil
		}
		prefix := "php" + short(v)
		var packages []string
		for _, e := range exts {
			var add []string
			switch e {
			case "cli":
				add = []string{prefix}
			case "mysql":
				add = []string{prefix + "-mysqli", prefix + "-pdo_mysql"}
			case "opcache":
				if v != "8.5" { // built into PHP 8.5
					add = []string{prefix + "-opcache"}
				}
			case "pgsql":
				add = []string{prefix + "-pgsql", prefix + "-pdo_pgsql"}
			case "sqlite3":
				add = []string{prefix + "-sqlite3", prefix + "-pdo_sqlite"}
			case "redis", "memcached":
				add = []string{prefix + "-pecl-" + e}
			case "bcmath", "exif", "ftp", "intl", "soap", "sockets", "fpm", "curl", "mbstring", "xml", "gd", "zip", "phar", "openssl", "tokenizer", "dom", "simplexml", "session", "ctype", "iconv", "fileinfo", "posix", "xmlreader", "xmlwriter":
				add = []string{prefix + "-" + e}
			default:
				return nil // do not guess names of unported extensions
			}
			for _, p := range add {
				if !slices.Contains(packages, p) {
					packages = append(packages, p)
				}
			}
		}
		return packages
	}
	if f.OwnPHP(v) {
		return nil
	}
	var out []string
	for _, e := range exts {
		if f != EL {
			out = append(out, "php"+v+"-"+e)
			continue
		}
		// Remi names the server php-fpm and the client php-cli like Debian, but calls the MySQL driver php-mysqlnd, has curl inside
		// php-common and zip as php-pecl-zip (checked on AlmaLinux 9 with php84, 2026-11-13).
		switch e {
		case "mysql":
			e = "mysqlnd"
		case "sqlite3":
			e = "pdo" // Remi ships sqlite3 and pdo_sqlite in the PDO RPM
		case "curl":
			e = "common"
		case "zip":
			e = "pecl-zip"
		case "redis":
			e = "pecl-redis6" // Remi's name for phpredis 6 (php-pecl-redis5 for older PHP is not offered by mpn on EL)
		case "memcached":
			e = "pecl-memcached"
		}
		p := "php" + short(v) + "-php-" + e
		if !slices.Contains(out, p) {
			out = append(out, p)
		}
	}
	return out
}

// ---- databases ------------------------------------------------------------------------------------------------------------------

// DBConfFile is where mpn writes its tuning of the database server.
func DBConfFile(engine string) string { return Current().DBConfFile(engine) }

func (f Family) DBConfFile(engine string) string {
	if f == Alpine {
		if engine != "mariadb" {
			return ""
		}
		return "/etc/my.cnf.d/zz-mpn.cnf"
	}
	if f == EL {
		return "/etc/my.cnf.d/99-mpn.cnf"
	}
	if engine == "mysql" {
		return "/etc/mysql/conf.d/99-mpn.cnf"
	}
	return "/etc/mysql/mariadb.conf.d/99-mpn.cnf"
}

// DBService is the service name of the database server.
func DBService(engine string) string { return Current().DBService(engine) }

func (f Family) DBService(engine string) string {
	if f == Alpine && engine != "mariadb" {
		return ""
	}
	if engine == "mysql" {
		if f == EL {
			return "mysqld"
		}
		return "mysql"
	}
	return "mariadb"
}

// DBPackage is the server package of an engine.
func DBPackage(engine string) string { return Current().DBPackage(engine) }

func (f Family) DBPackage(engine string) string {
	if f == Alpine {
		if engine == "mariadb" {
			return "mariadb"
		}
		return ""
	}
	if engine == "mysql" {
		return "mysql-community-server"
	}
	if f == EL {
		return "MariaDB-server"
	}
	return "mariadb-server"
}

// ---- other services -------------------------------------------------------------------------------------------------------------

// CronService is the unit that runs cron jobs, and CronPackage the package that brings it.
func CronService() string {
	if IsEL() {
		return "crond"
	}
	return "cron"
}

func CronPackage() string {
	if IsEL() {
		return "cronie"
	}
	return "cron"
}

// GPGVPackage gives the gpgv program, which checks the signature of a Node.js release: its own package on Debian and Ubuntu, part
// of gnupg2 on the RHEL family.
func GPGVPackage() string {
	if IsEL() {
		return "gnupg2"
	}
	return "gpgv"
}

// ---- packages -------------------------------------------------------------------------------------------------------------------

// InstallCommand is the command that installs packages without questions, waiting for another package manager to finish.
func InstallCommand(pkgs ...string) []string { return Current().InstallCommand(pkgs...) }

func (f Family) InstallCommand(pkgs ...string) []string {
	if f == Alpine {
		return append([]string{"apk", "add", "--no-cache"}, pkgs...)
	}
	if f == EL {
		return append([]string{"dnf", "-y", "-q", "--setopt=install_weak_deps=False", "install"}, pkgs...)
	}
	return append([]string{"env", "DEBIAN_FRONTEND=noninteractive", "apt-get", "-o", "DPkg::Lock::Timeout=300", "install", "-y"}, pkgs...)
}

// RefreshScript reads the package lists again, retrying for about five minutes: a fresh server often runs its own updates first.
func RefreshScript() string { return Current().RefreshScript() }

func (f Family) RefreshScript() string {
	if f == Alpine {
		return `for i in $(seq 1 30); do apk update && exit 0; sleep 10; done
echo "apk update kept failing for about 5 minutes" >&2; exit 1`
	}
	if f == EL {
		return `for i in $(seq 1 30); do dnf -q makecache && exit 0; sleep 10; done
echo "dnf makecache kept failing for about 5 minutes" >&2; exit 1`
	}
	return `for i in $(seq 1 30); do apt-get -o DPkg::Lock::Timeout=300 update && exit 0; sleep 10; done
echo "apt-get update kept failing for about 5 minutes" >&2; exit 1`
}

// InstalledScript prints "yes" when the package is installed.
func InstalledScript(pkg string) string {
	if IsEL() {
		return "rpm -q " + pkg + " >/dev/null 2>&1 && echo yes || true"
	}
	return "dpkg-query -W -f='${Status}' " + pkg + " 2>/dev/null | grep -q 'install ok installed' && echo yes || true"
}

// UninstallCommand removes packages but keeps their configuration files (apt remove; dnf keeps changed files as .rpmsave).
func UninstallCommand(pkgs ...string) []string {
	if IsEL() {
		return append([]string{"dnf", "-y", "-q", "remove"}, pkgs...)
	}
	return append([]string{"env", "DEBIAN_FRONTEND=noninteractive", "apt-get", "-o", "DPkg::Lock::Timeout=300", "remove", "-y"}, pkgs...)
}

// RemoveCommand removes packages and their configuration.
func RemoveCommand(pkgs ...string) []string {
	if IsEL() {
		return append([]string{"dnf", "-y", "-q", "remove"}, pkgs...)
	}
	return append([]string{"env", "DEBIAN_FRONTEND=noninteractive", "apt-get", "-o", "DPkg::Lock::Timeout=300", "purge", "-y"}, pkgs...)
}
