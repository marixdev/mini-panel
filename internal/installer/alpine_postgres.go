package installer

import (
	"fmt"

	"mpn/internal/distro"
	"mpn/internal/tune"
)

// AlpinePostgresPlan installs a single native major on a fresh PostgreSQL host.
// Never adopt or overwrite a cluster provisioned outside Mini Panel.
func AlpinePostgresPlan(v string, profile tune.Profile) (Plan, error) {
	if profile.Resource.Limited() {
		return nil, fmt.Errorf("PostgreSQL requires the full memory profile")
	}
	if v == "" {
		v = "18"
	}
	if v != "17" && v != "18" {
		return nil, fmt.Errorf("unsupported PostgreSQL major %q on Alpine", v)
	}
	data := "/var/lib/postgresql/" + v + "/data"
	pkg := "postgresql" + v
	acts := []Action{
		Run("sh", "-ec", `test ! -e /etc/init.d/postgresql
for d in /var/lib/postgresql/*/data; do
  [ ! -e "$d" ] || { echo "Existing PostgreSQL cluster: refusing to replace it" >&2; exit 1; }
done`),
		Run(distro.Alpine.InstallCommand(pkg, pkg+"-client", pkg+"-openrc")...),
		Run("/usr/sbin/pg_versions", "set-default", v),
		WriteFile("/etc/conf.d/postgresql", "pg_version="+v+"\nconf_dir="+data+"\nauto_setup=no\n", 0644),
		Run("sh", "-ec", `d=$1
if [ -e "$d" ]; then
  test -d "$d" && test -z "$(ls -A "$d")"
fi`, "mpn-pg-fresh", data),
		// APK/OpenRC may inherit a restrictive root umask. Initialize only the fresh,
		// checked paths with explicit postgres ownership and traversal permissions.
		Run("install", "-d", "-o", "postgres", "-g", "postgres", "-m", "0700", "/var/lib/postgresql", "/var/lib/postgresql/"+v, data),
		Run("rc-service", "postgresql", "setup"),
		Run("sh", "-ec", `test "$(cat "$1/PG_VERSION")" = "$2"; test -f "$1/postgresql.conf"`, "mpn-pg-check", data, v),
		WriteFile(data+"/pg_hba.conf", pgHBA, 0640),
		Run("chown", "postgres:postgres", data+"/pg_hba.conf"),
		WriteFile(data+"/99-mpn.conf", profile.AlpineLowMemory().PGConf(), 0644),
		Run("sh", "-ec", `printf "\\ninclude = '99-mpn.conf'\\n" >> "$1/postgresql.conf"`, "mpn-pg-conf", data),
		Run("rc-service", "postgresql", "start"),
		Run("runuser", "-u", "postgres", "--", "/usr/bin/psql", "-X", "-A", "-t", "-v", "ON_ERROR_STOP=1", "-d", "postgres", "-c", "SELECT 1"),
		Run("rc-update", "add", "postgresql", "default"),
	}
	return Plan{{Name: "PostgreSQL " + v + " (Alpine OpenRC)", Actions: acts}}, nil
}
