package apps

import (
	"strings"
	"testing"

	"mpn/internal/site"
)

func TestAlpineWordPressPlan(t *testing.T) {
	r, _ := Get(WordPressID)
	p := Params{
		Site:   site.Site{Name: "lab-wp", User: "labwp", Kind: site.PHP, PHPVersion: "8.4", Root: "/home/labwp/htdocs", Hostnames: []string{"wp.example.test"}},
		Recipe: r, DBName: "lab_wp", DBUser: "lab_wp", DBPass: "testPassword123",
		Title: "Lab", AdminUser: "labadmin", AdminEmail: "lab@example.test", AdminPass: "adminPassword123", Locale: "en_US",
		Alpine: true, DBSocket: "/run/mysqld/mysqld.sock",
	}
	prep, install, err := Plan(p)
	if err != nil {
		t.Fatal(err)
	}
	var all, argv string
	for _, step := range append(prep, install...) {
		for _, action := range step.Actions {
			all += action.Content + "\n" + action.Path + "\n" + strings.Join(action.Args, " ") + "\n"
			argv += strings.Join(action.Args, " ") + "\n"
		}
	}
	for _, want := range []string{"apk add", "php84-mysqli", "/usr/bin/php84", "--no-extract", "tar xzf", "verify-checksums", "localhost:/run/mysqld/mysqld.sock", "alpine-lab-wp"} {
		if !strings.Contains(all, want) {
			t.Errorf("missing %q", want)
		}
	}
	for _, banned := range []string{"systemctl", p.DBPass, p.AdminPass} {
		if strings.Contains(argv, banned) {
			t.Errorf("unexpected command content %q", banned)
		}
	}
	p.DBSocket = "remote.example.test"
	if _, _, err := Plan(p); err == nil {
		t.Fatal("remote database accepted")
	}
}

func TestAlpinePHPApplicationPlans(t *testing.T) {
	for _, rec := range All() {
		p := Params{Site: site.Site{Name: "lab", User: "lab", Kind: site.PHP, PHPVersion: "8.4", Root: "/home/lab/htdocs", Hostnames: []string{"lab.example.test"}}, Recipe: rec, Alpine: true, DBSocket: "/run/mysqld/mysqld.sock", DBName: "lab", DBUser: "lab", DBPass: "testPassword123", Title: "Lab", AdminUser: "labadmin", AdminEmail: "lab@example.test", AdminPass: "adminPassword123", Locale: "en_US"}
		prep, install, err := Plan(p)
		if err != nil {
			t.Fatalf("%s: %v", rec.ID, err)
		}
		var argv string
		for _, step := range append(prep, install...) {
			for _, a := range step.Actions {
				argv += strings.Join(a.Args, " ") + "\n"
			}
		}
		if strings.Contains(argv, "systemctl") || strings.Contains(argv, p.DBPass) {
			t.Fatalf("%s unsafe command", rec.ID)
		}
		if rec.DocRoot != site.AppDocumentRoot(rec.ID) {
			t.Fatal("application public root mismatch")
		}
		p.Site.PHPVersion = "8.2"
		if _, _, err := Plan(p); err != nil {
			t.Fatalf("%s source PHP: %v", rec.ID, err)
		}
		p.Site.PHPBackend = "apache"
		if _, _, err := Plan(p); err != nil {
			t.Fatalf("%s hybrid: %v", rec.ID, err)
		}
		p.Site.PHPVersion = "5.6"
		if _, _, err := Plan(p); err == nil {
			t.Fatalf("%s incompatible PHP accepted", rec.ID)
		}
	}
}
