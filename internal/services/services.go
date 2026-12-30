// Package services lists what the panel manages on a machine and what it can still install: the services that run as units (nginx, the
// database, PHP-FPM, the mail programs), the PHP and Node.js versions, and the database browser. The list is fixed here and follows what
// the installer of mpn really supports; a key that is not in it is refused, so the web side never names a unit of its own.
package services

import (
	"fmt"
	"regexp"
	"slices"
	"strings"

	"mpn/internal/apache"
	"mpn/internal/distro"
	"mpn/internal/installer"
	"mpn/internal/monitor"
	"mpn/internal/osinfo"
	"mpn/internal/site"
)

// The actions on a service. "reload" is offered only where the program can re-read its configuration without stopping.
const (
	Start   = "start"
	Stop    = "stop"
	Restart = "restart"
	Reload  = "reload"
)

// The groups of the page, in the order it draws them.
const (
	GroupService  = "service"
	GroupApache   = "apache"
	GroupDatabase = "database"
	GroupPHP      = "php"
	GroupNode     = "node"
	GroupCache    = "cache"
	GroupTool     = "tool"
)

// Def is a program that runs as a unit and is managed once it exists.
type Def struct {
	Key, Label string
	Group      string
	Units      []string // the first one that exists is the service; several names can lead to one program
	Actions    []string
	// Link is the page that sets the program up, for those the panel installs from a page of their own (mail, fail2ban). Absent says
	// the row is shown even when the program is not there, with a link to that page instead of a button.
	Link   string
	Absent bool
}

// Defs is every unit except PHP-FPM, which has one entry per version (see PHPKey). The panel itself, SSH and the firewall are not here:
// stopping them would lock the person out, and the Monitor page already shows them.
var Defs = []Def{
	{Key: "nginx", Label: "nginx", Group: GroupService, Units: []string{"nginx.service"}, Actions: []string{Start, Restart, Reload}},
	{Key: "database", Label: "MariaDB / MySQL", Group: GroupDatabase, Units: []string{"mariadb.service", "mysql.service", "mysqld.service"}, Actions: []string{Start, Stop, Restart}},
	{Key: "fail2ban", Label: "fail2ban", Group: GroupService, Units: []string{"fail2ban.service"}, Actions: []string{Start, Stop, Restart, Reload}, Link: "/security", Absent: true},
	{Key: "postfix", Label: "Postfix", Group: GroupService, Units: []string{"postfix.service"}, Actions: []string{Start, Stop, Restart, Reload}, Link: "/email", Absent: true},
	{Key: "dovecot", Label: "Dovecot", Group: GroupService, Units: []string{"dovecot.service"}, Actions: []string{Start, Stop, Restart, Reload}, Link: "/email"},
	{Key: "opendkim", Label: "OpenDKIM", Group: GroupService, Units: []string{"opendkim.service"}, Actions: []string{Start, Stop, Restart}, Link: "/email"},
	{Key: "notify", Label: "Telegram (mpn-notify)", Group: GroupService, Units: []string{"mpn-notify.service"}, Actions: []string{Start, Stop, Restart}, Link: "/notify"},
	// PostgreSQL is a server of its own beside MariaDB or MySQL. Debian and Ubuntu run one cluster per version (postgresql@18-main), the
	// RHEL family one unit per version (postgresql-18).
	{Key: Postgres, Label: "PostgreSQL", Group: GroupDatabase, Units: []string{"postgresql@18-main.service", "postgresql@17-main.service", "postgresql-18.service", "postgresql-17.service"}, Actions: []string{Start, Stop, Restart, Reload}},
}

// PhpMyAdmin is not a unit: it is files and a pool of PHP-FPM, installed by the panel and opened from the Databases tab. Adminer is the
// same for PostgreSQL, and is installed together with it.
const (
	PhpMyAdmin = "phpmyadmin"
	Adminer    = "adminer"
	Postgres   = "postgresql"
	SQLite     = "sqlite"
	// Redis and Memcached are programs here; each website that wants one runs its own server (see installer/cache.go), so the rows have
	// no start or stop of their own.
	Redis     = "redis"
	Memcached = "memcached"
)

// PGSeries are the major versions of PostgreSQL the panel installs.
var PGSeries = []string{"17", "18"}

// ValidPGSeries reports whether v is one of them.
func ValidPGSeries(v string) error {
	if !slices.Contains(PGSeries, v) {
		return fmt.Errorf("PostgreSQL version %q must be one of %s", v, strings.Join(PGSeries, ", "))
	}
	return nil
}

var phpActions = []string{Start, Stop, Restart, Reload}

// PHPKey is the key of a PHP version, such as "php-8.4"; NodeKey that of a Node.js major version, such as "node-22".
func PHPKey(v string) string  { return "php-" + v }
func NodeKey(v string) string { return "node-" + v }

func phpUnit(v string) string { return distro.PHPService(v) + ".service" }

func find(key string) (Def, bool) {
	for _, d := range Defs {
		if d.Key == key {
			return d, true
		}
	}
	return Def{}, false
}

func phpVersion(key string) (string, bool) {
	v, ok := strings.CutPrefix(key, "php-")
	return v, ok && site.ValidPHPVersion(v)
}

func nodeVersion(key string) (string, bool) {
	v, ok := strings.CutPrefix(key, "node-")
	return v, ok && slices.Contains(site.NodeVersions, v)
}

// ValidAction reports whether action may be done to the service named by key. The check is on the shape only; whether the service
// is installed is found out when it is done.
func ValidAction(key, action string) error {
	var allowed []string
	if _, ok := phpVersion(key); ok {
		allowed = phpActions
	} else if d, ok := find(key); ok {
		allowed = d.Actions
	} else {
		return fmt.Errorf("service %q is not one that the panel manages", key)
	}
	if !slices.Contains(allowed, action) {
		return fmt.Errorf("a service cannot be asked to %q here", action)
	}
	return nil
}

// ValidInstall reports whether key is something the panel can install: the database browser, a PHP or Node.js version, or a database
// server.
func ValidInstall(key string) error {
	switch key {
	case PhpMyAdmin, Adminer, Postgres, SQLite, Redis, Memcached, Python, "mariadb", "mysql":
		return nil
	}
	if _, ok := phpVersion(key); ok {
		return nil
	}
	if _, ok := nodeVersion(key); ok {
		return nil
	}
	return fmt.Errorf("the panel cannot install %q", key)
}

// ValidRemove reports whether key is something the panel removes: a PHP or Node.js version, fail2ban, Redis, Memcached or
// PostgreSQL (with Adminer, which has no button of its own: it goes with the server it is for). phpMyAdmin has none either: it is
// part of the database server, and goes with it. MariaDB, MySQL and the mail programs
// are never removed from the panel.
func ValidRemove(key string) error {
	switch key {
	case "fail2ban", Redis, Memcached, Postgres:
		return nil
	}
	if _, ok := phpVersion(key); ok {
		return nil
	}
	if _, ok := nodeVersion(key); ok {
		return nil
	}
	return fmt.Errorf("the panel does not remove %q", key)
}

// InstallVersion splits a "php-8.4" or "node-22" key into its kind and version.
func InstallVersion(key string) (kind, version string, ok bool) {
	if v, ok := phpVersion(key); ok {
		return GroupPHP, v, true
	}
	if v, ok := nodeVersion(key); ok {
		return GroupNode, v, true
	}
	return "", "", false
}

// Candidates returns the units a service may be, in the order to try them.
func Candidates(key string) ([]string, bool) {
	if v, ok := phpVersion(key); ok {
		return []string{phpUnit(v)}, true
	}
	if d, ok := find(key); ok {
		return d.Units, true
	}
	return nil, false
}

// Item is one row of the page.
type Item struct {
	Key         string   `json:"key"`
	Label       string   `json:"label"`
	Group       string   `json:"group"`
	Installed   bool     `json:"installed"`
	Unit        string   `json:"unit,omitempty"`
	State       string   `json:"state,omitempty"` // what systemd says: active, inactive, failed...
	Active      bool     `json:"active"`
	Actions     []string `json:"actions,omitempty"`
	Installable bool     `json:"installable"`
	Version     string   `json:"version,omitempty"`
	Needs       string   `json:"needs,omitempty"` // what is missing for an install: "panel" or "database"
	Note        string   `json:"note,omitempty"`  // what an install also changes: "legacyauth" (MySQL gets the old password plugin)
	Link        string   `json:"link,omitempty"`  // the page that sets this program up
	// Removable says the row has a button to remove it; UsedBy are the websites that keep it (the button is then off).
	Removable bool     `json:"removable,omitempty"`
	UsedBy    []string `json:"used_by,omitempty"`
	// Series are the versions of a database server this machine's release can install, oldest first, and DefaultSeries the one chosen when
	// none is asked for. Only the rows that install MariaDB or MySQL have them.
	Series        []string `json:"series,omitempty"`
	DefaultSeries string   `json:"default_series,omitempty"`
}

var seriesRe = regexp.MustCompile(`^[0-9]{1,2}\.[0-9]{1,2}$`)

// ValidSeries reports whether s has the shape of a database version such as "11.8". Whether this release offers it is decided where the
// plan is made, which knows the release.
func ValidSeries(s string) error {
	if !seriesRe.MatchString(s) {
		return fmt.Errorf("database version %q must look like 11.8", s)
	}
	return nil
}

// Probe is what Status asks of the machine, so a test can answer without one.
type Probe struct {
	State    monitor.UnitState
	Node     []string // the installed Node.js major versions
	Exists   func(path string) bool
	ReadFile func(path string) (string, error)
	Series   func(engine string) []string // the versions of "mariadb", "mysql" or "postgresql" this release offers; nil leaves the choice out
	Sites    []site.Site                  // the websites, for what keeps a version in use
	// Caches are the websites that run their own Redis or Memcached, by kind.
	Caches map[string][]string
	// PGSites are the websites with a database on PostgreSQL; the server cannot be removed while there are any.
	PGSites []string
}

// panelConf is the file the panel's nginx block is written to; it is there on every machine the panel was installed on.
const panelConf = "/etc/nginx/conf.d/01-mpn-panel.conf"

func (p Probe) unit(key string) (id, state string) {
	cands, _ := Candidates(key)
	for _, u := range cands {
		if id, st := p.State(u); id != "" {
			return id, st
		}
	}
	return "", ""
}

// Status lists what is installed and what could be installed. Versions are listed newest first.
func Status(p Probe) []Item {
	var out []Item
	dbID, pgID := "", ""
	for _, d := range Defs {
		id, st := p.unit(d.Key)
		switch {
		case id != "":
			label := d.Label
			if d.Key == Postgres {
				pgID = id
				label = "PostgreSQL " + pgVersionOf(id)
			}
			if d.Key == "database" {
				dbID = id
				if l := map[string]string{"mariadb.service": "MariaDB", "mysql.service": "MySQL", "mysqld.service": "MySQL"}[id]; l != "" {
					label = l // the server that is there, not both names
				}
			}
			out = append(out, Item{Key: d.Key, Label: label, Group: d.Group, Installed: true, Unit: id, State: st, Active: st == "active", Actions: d.Actions, Link: d.Link})
		case d.Absent:
			out = append(out, Item{Key: d.Key, Label: d.Label, Group: d.Group, Link: d.Link})
		}
	}
	for _, website := range p.Sites {
		if !website.Apache() || !site.ValidName(website.Name) {
			continue
		}
		unit := apache.Unit(website)
		engineID, engineState := p.State(unit)
		socketID, socketState := p.State(apache.Front(website) + ".socket")
		state := "inactive"
		switch {
		case engineState == "failed" || socketState == "failed":
			state = "failed"
		case engineID == "" || socketID == "" || engineState == "" || socketState == "":
			state = "unavailable"
		case engineState == "active" && socketState == "active":
			state = "active"
		case engineState == "activating" || socketState == "activating":
			state = "activating"
		}
		out = append(out, Item{
			Key: unit, Label: website.Name, Group: GroupApache, Installed: engineID != "",
			Unit: unit, State: state, Active: state == "active", Link: "/sites/" + website.Name,
		})
	}
	if dbID == "" { // the only time a database server is offered: with one on the machine there is nothing to choose
		for _, e := range []struct{ key, label string }{{"mariadb", "MariaDB"}, {"mysql", "MySQL"}} {
			it := Item{Key: e.key, Label: e.label, Group: GroupDatabase, Installable: true}
			if p.Series != nil {
				it.Series, it.DefaultSeries = p.Series(e.key), osinfo.DefaultSeries(e.key)
			}
			out = append(out, it)
		}
	}
	if pgID == "" { // PostgreSQL is offered beside MariaDB or MySQL, in the version chosen; Adminer comes with it
		it := Item{Key: Postgres, Label: "PostgreSQL", Group: GroupDatabase, Installable: true}
		if p.Series != nil {
			it.Series, it.DefaultSeries = p.Series(Postgres), osinfo.DefaultSeries(Postgres)
		}
		out = append(out, it)
	}
	out = append(out, SQLiteStatus(p.Exists))
	for _, c := range []struct{ key, label string }{{Redis, "Redis"}, {Memcached, "Memcached"}} {
		it := Item{Key: c.key, Label: c.label, Group: GroupCache}
		for _, b := range installer.CacheBinaries(c.key) {
			if p.Exists(b) {
				it.Installed = true
			}
		}
		it.Installable = !it.Installed
		it.UsedBy = append(it.UsedBy, p.Caches[c.key]...)
		out = append(out, it)
	}
	for _, v := range slices.Backward(site.PHPVersions) {
		it := Item{Key: PHPKey(v), Label: "PHP-FPM " + v, Group: GroupPHP}
		if id, st := p.State(phpUnit(v)); id != "" {
			it.Installed, it.Unit, it.State, it.Active, it.Actions = true, id, st, st == "active", phpActions
		} else {
			it.Installable = true
			if v < "7.4" && (dbID == "mysql.service" || dbID == "mysqld.service") {
				// PHP before 7.4 signs in to MySQL 8 only with the old password plugin; the install turns it on when it is off.
				it.Note = "legacyauth"
			}
		}
		out = append(out, it)
	}
	for _, v := range slices.Backward(site.NodeVersions) {
		it := Item{Key: NodeKey(v), Label: "Node.js " + v, Group: GroupNode}
		if slices.Contains(p.Node, v) {
			it.Installed = true
		} else {
			it.Installable = true
		}
		out = append(out, it)
	}
	pma := Item{Key: PhpMyAdmin, Label: "phpMyAdmin", Group: GroupTool}
	if p.Exists(installer.PMAVersionFile) {
		pma.Installed = true
		if v, err := p.ReadFile(installer.PMAVersionFile); err == nil {
			pma.Version = strings.TrimSpace(v)
		}
	} else if !p.Exists(panelConf) {
		pma.Needs = "panel"
	} else if dbID == "" {
		pma.Needs = "database"
	} else {
		pma.Installable = true
	}
	out = append(out, pma)
	adm := Item{Key: Adminer, Label: "Adminer", Group: GroupTool}
	if p.Exists(installer.AdminerVersionFile) {
		adm.Installed = true
		if v, err := p.ReadFile(installer.AdminerVersionFile); err == nil {
			adm.Version = strings.TrimSpace(v)
		}
	} else if !p.Exists(panelConf) {
		adm.Needs = "panel"
	} else if pgID == "" {
		adm.Needs = "postgres"
	} else {
		adm.Installable = true
	}
	out = append(out, adm)
	for i := range out {
		it := &out[i]
		if !it.Installed || ValidRemove(it.Key) != nil {
			continue
		}
		it.Removable = true
		for _, s := range p.Sites {
			if (it.Group == GroupPHP && s.Kind == site.PHP && PHPKey(s.PHPVersion) == it.Key) || (it.Group == GroupNode && s.Kind == site.Node && NodeKey(s.NodeVersion) == it.Key) {
				it.UsedBy = append(it.UsedBy, s.Name)
			}
		}
		if it.Key == PHPKey("8.3") && pma.Installed {
			it.UsedBy = append(it.UsedBy, "phpMyAdmin")
		}
		if it.Key == PHPKey("8.3") && adm.Installed {
			it.UsedBy = append(it.UsedBy, "Adminer")
		}
		if it.Key == Postgres {
			it.UsedBy = append(it.UsedBy, p.PGSites...)
		}
	}
	return out
}

// pgVersionOf reads the major version out of the unit of PostgreSQL ("postgresql@18-main.service", "postgresql-17.service").
func pgVersionOf(unit string) string {
	for _, v := range PGSeries {
		if strings.Contains(unit, "@"+v+"-") || strings.Contains(unit, "-"+v+".") {
			return v
		}
	}
	return ""
}

// PGVersionOf is pgVersionOf for the command line.
func PGVersionOf(unit string) string { return pgVersionOf(unit) }
