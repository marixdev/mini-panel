package installer

import (
	"fmt"
	"strings"

	"mpn/internal/aptsrc"
	"mpn/internal/distro"
)

// PostgreSQL, from the PGDG repositories (apt.postgresql.org, download.postgresql.org) in the major version the person chose. It is a
// server of its own beside MariaDB or MySQL: the sites' databases say which server they live on (store.Database.Engine). The server
// listens on the loopback addresses only and takes passwords as SCRAM; the postgres account reaches it over its socket (peer), which is
// how mpn makes the roles and databases of the sites.

// pgRPMKeyFPR is one of the two keys in PGDG-RPM-GPG-KEY-RHEL, the file the PGDG repositories for the RHEL family are signed with
// (checked 2026-12-04; the other key in the file is 190043FB30BA8636FCB021BEC07038AF3576435C).
const pgRPMKeyFPR = "D4BF08AE67A0B4C7A1DBCCD240BCA2B408B40D20"

// pgHBA lets local accounts in by peer (postgres runs mpn's SQL that way) and every connection over the loopback addresses by SCRAM
// password. Nothing from another machine is accepted, whatever listen_addresses says.
const pgHBA = `# Written by mpn. Changes are overwritten when PostgreSQL is installed again.
# TYPE  DATABASE  USER  ADDRESS        METHOD
local   all       all                  peer
host    all       all   127.0.0.1/32   scram-sha-256
host    all       all   ::1/128        scram-sha-256
`

// PGPaths are where one major version keeps its files and which unit runs it, by family.
type PGPaths struct {
	Unit, ConfDir, HBA, Bin string
}

// PGPathsFor returns the paths of version v on this family. Debian and Ubuntu run one cluster, "main"; the RHEL family runs the data
// folder of the version.
func PGPathsFor(v string) PGPaths {
	if distro.IsEL() {
		data := "/var/lib/pgsql/" + v + "/data"
		return PGPaths{Unit: "postgresql-" + v, ConfDir: data + "/conf.d", HBA: data + "/pg_hba.conf", Bin: "/usr/pgsql-" + v + "/bin"}
	}
	etc := "/etc/postgresql/" + v + "/main"
	return PGPaths{Unit: "postgresql@" + v + "-main", ConfDir: etc + "/conf.d", HBA: etc + "/pg_hba.conf", Bin: "/usr/lib/postgresql/" + v + "/bin"}
}

// pgKeyScript fetches the apt key over HTTPS and keeps it only when it holds the fingerprint of PGDG.
func pgKeyScript(src aptsrc.Source) string {
	return `set -eu
t=$(mktemp); trap 'rm -f "$t"' EXIT
curl -fsSL --retry 3 --proto '=https' '` + src.KeyURL + `' -o "$t"
gpg --batch --with-colons --show-keys "$t" | awk -F: '$1=="fpr"{print $10}' | grep -qx ` + aptsrc.PostgresKeyFPR + ` \
  || { echo "the key from ` + src.KeyURL + ` is not the one this installer expects" >&2; exit 1; }
install -m 0644 "$t" ` + src.KeyFile
}

// elPGRepo is the repository of one major version at download.postgresql.org.
func elPGRepo(v string) string {
	return `# Written by mpn.
[pgdg` + v + `]
name=PostgreSQL ` + v + ` for RHEL $releasever - $basearch
baseurl=https://download.postgresql.org/pub/repos/yum/` + v + `/redhat/rhel-$releasever-$basearch
enabled=1
gpgcheck=1
gpgkey=file:///etc/pki/rpm-gpg/PGDG-RPM-GPG-KEY-RHEL
`
}

// pgPHPExtActions add the PostgreSQL driver of PHP to every installed PHP version that has packages, and reload the FPM of the ones
// that run, so the sites can connect without a restart of their own.
func pgPHPExtActions(versions []string) []Action {
	return phpExtActions(versions, "pgsql")
}

// PostgresPlan installs PostgreSQL of the major version o.PGSeries ("17" or "18"; the default when empty) with settings for this
// machine, and the PHP driver for the PHP versions in o.PHPVersions.
func PostgresPlan(o Options) (Plan, error) {
	v := o.PGSeries
	if v == "" {
		v = "18"
	}
	if !o.Target.HasSeries("postgresql", v) {
		return nil, fmt.Errorf("PostgreSQL %s is not offered on %s %s; choose one of: %s", v, o.Target.ID, o.Target.Version, strings.Join(o.Target.Series("postgresql"), ", "))
	}
	p := PGPathsFor(v)
	var acts []Action
	if o.Target.EL() {
		acts = append(acts,
			Run("sh", "-c", keyScript("https://download.postgresql.org/pub/repos/yum/keys/PGDG-RPM-GPG-KEY-RHEL", pgRPMKeyFPR, "/etc/pki/rpm-gpg/PGDG-RPM-GPG-KEY-RHEL")),
			WriteFile("/etc/yum.repos.d/pgdg"+v+".repo", elPGRepo(v), 0o644),
			// EL9 has a postgresql module of its own, which would hide the packages of PGDG.
			Run("sh", "-c", "dnf -y -q module disable postgresql 2>/dev/null || true"),
			aptInstall("postgresql"+v+"-server", "postgresql"+v),
			Run("sh", "-c", `[ -s /var/lib/pgsql/`+v+`/data/PG_VERSION ] || PGSETUP_INITDB_OPTIONS='--auth-local=peer --auth-host=scram-sha-256 --encoding=UTF8' /usr/pgsql-`+v+`/bin/postgresql-`+v+`-setup initdb`),
			// The stock postgresql.conf of initdb reads no folder of extra settings; Debian's does (conf.d).
			Run("sh", "-c", `f=/var/lib/pgsql/`+v+`/data/postgresql.conf; grep -qx "include_dir = 'conf.d'" "$f" || echo "include_dir = 'conf.d'" >> "$f"`),
		)
	} else {
		src, err := aptsrc.Postgres(o.Target, v)
		if err != nil {
			return nil, err
		}
		acts = append(acts,
			aptInstall("gnupg", "ca-certificates"),
			Run("sh", "-c", pgKeyScript(src)),
			WriteFile(src.Path(), src.Content, 0o644),
			aptUpdate(),
			// The package makes the cluster "main" and starts it.
			aptInstall("postgresql-"+v, "postgresql-client-"+v),
		)
	}
	acts = append(acts,
		Run("install", "-d", "-o", "postgres", "-g", "postgres", "-m", "0750", p.ConfDir),
		WriteFile(p.ConfDir+"/99-mpn.conf", o.Profile.PGConf(), 0o644),
		WriteFile(p.HBA, pgHBA, 0o640),
		Run("chown", "postgres:postgres", p.HBA),
		Run("systemctl", "enable", p.Unit),
		Run("systemctl", "restart", p.Unit),
	)
	plan := Plan{{Name: "PostgreSQL " + v, Actions: acts}}
	if ext := pgPHPExtActions(o.PHPVersions); len(ext) > 0 {
		plan = append(plan, Step{Name: "PHP driver for PostgreSQL", Actions: ext})
	}
	return plan, nil
}

// PostgresRemovePlan removes the PostgreSQL server of version v, and Adminer first when it is there (it is for nothing else). The
// caller refuses while a website still has a database on the server. The packages are removed, not purged: the data folder
// (/var/lib/postgresql/<v>, /var/lib/pgsql/<v>) and the settings stay, so installing the same version again finds them.
func PostgresRemovePlan(v string, adminer bool) (Plan, error) {
	if v != "17" && v != "18" {
		return nil, fmt.Errorf("PostgreSQL %q is not a version mpn installs", v)
	}
	var plan Plan
	if adminer {
		plan = append(plan, AdminerRemovePlan()...)
	}
	p := PGPathsFor(v)
	// postgresql-common holds the unit template postgresql@.service; left behind, the cluster of v would still show as a unit.
	pkgs := []string{"postgresql-" + v, "postgresql-client-" + v, "postgresql-common", "postgresql-client-common"}
	if distro.IsEL() {
		pkgs = []string{"postgresql" + v + "-server", "postgresql" + v}
	}
	plan = append(plan, Step{Name: "remove PostgreSQL " + v, Actions: []Action{
		Run("sh", "-c", "systemctl disable --now "+p.Unit+" 2>/dev/null || true"),
		Run(distro.UninstallCommand(pkgs...)...),
	}})
	return plan, nil
}
