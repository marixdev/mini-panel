package installer

import (
	"fmt"
	"strings"

	"mpn/internal/tune"
)

// BuildAlpineBase is an isolated experimental plan. Do not route the production
// installer through it: the panel, root helper, sites and upgrades are not ported.
func BuildAlpineBase(osRelease, php, engine string, p tune.Profile) (Plan, error) {
	values := map[string]string{}
	for _, line := range strings.Split(osRelease, "\n") {
		k, v, ok := strings.Cut(line, "=")
		if ok {
			values[k] = strings.Trim(strings.TrimSpace(v), "\"'")
		}
	}
	version := values["VERSION_ID"]
	if values["ID"] != "alpine" || (version != "3.25" && !strings.HasPrefix(version, "3.25.")) {
		return nil, fmt.Errorf("experimental base plan requires Alpine 3.25")
	}
	if php != "8.4" && php != "none" {
		return nil, fmt.Errorf("unsupported experimental Alpine PHP version %q", php)
	}
	if engine != "mariadb" && engine != "none" {
		return nil, fmt.Errorf("unsupported experimental Alpine database %q", engine)
	}

	pkgs := []string{"apk", "add", "--no-cache", "openrc", "ca-certificates", "curl", "nginx", "nginx-openrc", "nftables"}
	if php == "8.4" {
		pkgs = append(pkgs, "php84", "php84-fpm", "php84-mysqli", "php84-pdo_mysql", "php84-opcache")
	}
	if engine == "mariadb" {
		pkgs = append(pkgs, "mariadb", "mariadb-client", "mariadb-openrc")
	}
	plan := Plan{
		{"Alpine base packages (firewall not enabled)", []Action{Run(pkgs...)}},
		{"Nginx on OpenRC", []Action{
			Run("rc-service", "nginx", "checkconfig"), Run("rc-update", "add", "nginx", "default"), Run("rc-service", "nginx", "start"),
		}},
	}
	if php == "8.4" {
		plan = append(plan, Step{"PHP 8.4 FPM on OpenRC", []Action{
			WriteFile("/etc/php84/conf.d/99-mpn-opcache.ini", p.OpcacheINI(), 0644),
			Run("php-fpm84", "-t"), Run("rc-update", "add", "php-fpm84", "default"), Run("rc-service", "php-fpm84", "start"),
		}})
	}
	if engine == "mariadb" {
		conf, err := p.DBConf(engine)
		if err != nil {
			return nil, err
		}
		// Alpine ships skip-networking by default. Keep the profile's loopback
		// bind address, but enable TCP for local site accounts.
		conf += "skip-networking=0\n"
		plan = append(plan, Step{"MariaDB on OpenRC", []Action{
			WriteFile("/etc/my.cnf.d/zz-mpn.cnf", conf, 0644),
			Run("sh", "-ec", "if [ ! -d /var/lib/mysql/mysql ]; then rc-service mariadb setup; fi"),
			Run("rc-update", "add", "mariadb", "default"), Run("rc-service", "mariadb", "start"),
		}})
	}
	return plan, nil
}
