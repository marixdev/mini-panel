package installer

import (
	"strings"
	"testing"

	"mpn/internal/osinfo"
	"mpn/internal/site"
	"mpn/internal/tune"
)

func planText(p Plan) string {
	var b strings.Builder
	for _, s := range p {
		for _, a := range s.Actions {
			b.WriteString(strings.Join(a.Args, " ") + "\n" + a.Path + "\n" + a.Content + "\n")
		}
	}
	return b.String()
}

func TestPostgresComesFromPGDGInTheChosenVersion(t *testing.T) {
	o := Options{Target: bookworm, Profile: tune.New(tune.Input{RAMMB: 2048, CPUs: 2}), PGSeries: "17", PHPVersions: []string{"8.3"}}
	p, err := PostgresPlan(o)
	if err != nil {
		t.Fatal(err)
	}
	txt := planText(p)
	for _, want := range []string{"postgresql-17", "bookworm-pgdg", "B97B0AFCAA1A47F044F244A07FCC7D46ACCC4CF8", "listen_addresses = 'localhost'",
		"scram-sha-256", "/etc/postgresql/17/main/pg_hba.conf", "postgresql@17-main", "php8.3-pgsql"} {
		if !strings.Contains(txt, want) {
			t.Errorf("plan lacks %q", want)
		}
	}
	if strings.Contains(txt, "0.0.0.0") || strings.Contains(txt, " trust") {
		t.Error("the server must not be open beyond this machine, nor trust anybody")
	}
	if _, err := PostgresPlan(Options{Target: bookworm, PGSeries: "16"}); err == nil {
		t.Error("a version that is not offered must be refused")
	}
	el := osinfo.Target{ID: "almalinux", Version: "9", Codename: "el9"}
	pe, err := PostgresPlan(Options{Target: el, Profile: tune.New(tune.Input{RAMMB: 1024, CPUs: 1})})
	if err != nil {
		t.Fatal(err)
	}
	if txt := planText(pe); !strings.Contains(txt, "postgresql18-server") || !strings.Contains(txt, pgRPMKeyFPR) || !strings.Contains(txt, "rhel-$releasever-$basearch") {
		t.Errorf("EL plan:\n%s", txt)
	}
}

func TestAdminerIsCheckedAndOnlyItsEntryPointRuns(t *testing.T) {
	p, err := AdminerPlan(Options{Target: bookworm, Profile: tune.New(tune.Input{RAMMB: 1024, CPUs: 1}), PanelPort: 2610, PHPVersions: []string{"8.3"}})
	if err != nil {
		t.Fatal(err)
	}
	txt := planText(p)
	for _, want := range []string{adminerSHA256, "sha256sum -c", "-adminer-port 2613", "location ^~ /_adminer/ { return 404; }", "mpn-adminer-clean.timer"} {
		if !strings.Contains(txt, want) {
			t.Errorf("plan lacks %q", want)
		}
	}
	n := AdminerNginx(2610, 2613)
	for _, want := range []string{"listen 2613 ssl http2;", "auth_request /_mpn_auth;", "fastcgi_param SCRIPT_FILENAME " + adminerDir + "/index.php;", "location / { return 404; }",
		"return 302 https://$host:2610/login;"} {
		if !strings.Contains(n, want) {
			t.Errorf("nginx lacks %q", want)
		}
	}
	if strings.Contains(n, `\.php$`) {
		t.Error("no PHP file other than index.php may run")
	}
	if _, err := AdminerPlan(Options{Target: bookworm, PanelPort: 2610, AdminerPort: 2611}); err == nil {
		t.Error("the port of phpMyAdmin must be refused")
	}
}

func TestAdminerPluginTradesTicketsAndLocksTheVisit(t *testing.T) {
	f := AdminerFiles(2610)
	pl := f[adminerDir+"/adminer-plugins.php"]
	for _, want := range []string{"'/run/mpn-web/web.sock'", "'" + AdminerKeyFile + "'", "'2610'", "/_adminer/ticket?t=", "/_adminer/end?u=",
		"session_regenerate_id(true)", "unset($_POST['auth']", "function verifyVersion", "connect-src", "MPN_LOGO", "data:image/svg+xml;base64,", "adminer-theme", "pma_[0-9a-z]{6,8}_[0-9a-z]{8}", "hash_equals"} {
		if !strings.Contains(pl, want) {
			t.Errorf("plugin lacks %q", want)
		}
	}
	if strings.Contains(pl, "@BACKEND@") || strings.Contains(pl, "@KEYFILE@") || strings.Contains(pl, "@PANELPORT@") {
		t.Error("placeholders must be filled in")
	}
	css := f[adminerDir+"/adminer.css"]
	for _, want := range []string{"/* Adminer theme \"Mini Panel\"", "html[data-theme=\"dark\"]", "body.mpn-gate", "prefers-reduced-motion", ":focus-visible", ".theme-toggle"} {
		if !strings.Contains(css, want) {
			t.Errorf("skin lacks %q", want)
		}
	}
}

func TestEachWebsiteCacheIsItsOwn(t *testing.T) {
	s := site.Site{Name: "blog", Kind: site.PHP, User: "blog", Root: "/home/blog/htdocs", PHPVersion: "8.3", Hostnames: []string{"blog.example.com"}}
	u, err := CacheUnit(CacheRedis, s, 64, bookworm)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"User=blog", "--port 0", "--unixsocket /run/mpn-redis/blog/redis.sock", "--unixsocketperm 700", "--maxmemory 64mb", "RuntimeDirectoryMode=0700",
		"Slice=mpn-bg.slice", "PrivateNetwork=yes", "--save \"\""} {
		if !strings.Contains(u, want) {
			t.Errorf("redis unit lacks %q", want)
		}
	}
	m, err := CacheUnit(CacheMemcached, s, 32, bookworm)
	if err != nil || !strings.Contains(m, "-s /run/mpn-memcached/blog/memcached.sock") || !strings.Contains(m, "-a 0700") || !strings.Contains(m, "-m 32") {
		t.Errorf("memcached unit: %v\n%s", err, m)
	}
	if _, err := CacheUnit(CacheRedis, s, 8, bookworm); err == nil {
		t.Error("too little memory must be refused")
	}
	if _, err := CacheUnit("mongodb", s, 64, bookworm); err == nil {
		t.Error("unknown kind must be refused")
	}
	if _, err := CacheRemovePlan(CacheRedis, bookworm, []string{"blog"}); err == nil {
		t.Error("a program in use must not be removed")
	}
	el10 := osinfo.Target{ID: "almalinux", Version: "10", Codename: "el10"}
	if u, _ := CacheUnit(CacheRedis, s, 64, el10); !strings.Contains(u, "/usr/bin/valkey-server") {
		t.Error("EL10 has Valkey, not Redis")
	}
}
