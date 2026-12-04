package installer

import (
	"fmt"
	"strings"

	"mpn/internal/distro"
	"mpn/internal/tune"
)

// LegacyAuthFile is where the old password plugin of MySQL is turned on when PHP older than 7.4 is added to a machine whose MySQL was
// installed without it. It sorts after 99-mpn.cnf, so it holds only those lines and the tuning stays where it was.
func LegacyAuthFile() string {
	return strings.TrimSuffix(distro.DBConfFile("mysql"), "99-mpn.cnf") + "99-mpn_legacy.cnf"
}

// LegacyAuthNote is what the person is told after the plugin was turned on: it is the default for the users made from now on, while a
// user that exists keeps the plugin it was made with, until its password is set again.
const LegacyAuthNote = "note: MySQL now lets PHP older than 7.4 sign in. Database users made before this keep the stronger login, which that PHP cannot use: set the password of such a user again (Databases tab of its website, or mpn db passwd) before a website on old PHP uses it."

// legacyAuthRestart restarts MySQL with the file and waits until it answers. A server that does not start gets the file taken away and
// is started again, so the websites keep their database whatever happens.
func legacyAuthRestart() string {
	return `up() { systemctl restart ` + distro.DBService("mysql") + ` || return 1; for i in $(seq 1 30); do mysqladmin ping --silent 2>/dev/null && return 0; sleep 2; done; return 1; }
up && exit 0; rm -f ` + LegacyAuthFile() + `; up; echo 'MySQL did not start with the old password plugin, so it was turned off again' >&2; exit 1`
}

// LegacyAuthStep is the name of the step of LegacyAuthPlan.
const LegacyAuthStep = "mysql old password plugin"

// LegacyAuthPlan turns the old password plugin of MySQL on for one series ("8.0" or "8.4"), for PHP older than 7.4.
func LegacyAuthPlan(series string) (Plan, error) {
	conf := tune.LegacyAuthConf(series)
	if conf == "" {
		return nil, fmt.Errorf("MySQL %s has no old password plugin to turn on", series)
	}
	conf = "# Written by mpn: PHP older than 7.4 is installed, and it signs in to MySQL only with the old password plugin.\n[mysqld]\n" + conf
	return Plan{{LegacyAuthStep, []Action{
		WriteFile(LegacyAuthFile(), conf, 0o644),
		Run("sh", "-c", legacyAuthRestart()),
	}}}, nil
}
