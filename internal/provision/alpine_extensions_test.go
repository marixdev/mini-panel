package provision

import (
	"mpn/internal/installer"
	"mpn/internal/site"
	"mpn/internal/tune"
	"strings"
	"testing"
)

func TestAlpineExtensionProfileSwitchOrder(t *testing.T) {
	old := site.Site{Name: "demo", User: "demo", Kind: site.PHP, PHPVersion: "8.4", Root: "/home/demo/htdocs", Hostnames: []string{"demo.example.com"}}
	cur := old
	cur.PHPExtensions = map[string]bool{"sqlite3": false}
	o := Options{Profile: tune.New(tune.Input{RAMMB: 512, CPUs: 1})}
	p, err := AlpineChangePlan(old, cur, o)
	if err != nil {
		t.Fatal(err)
	}
	if len(p) != 3 || p[0].Name != "Isolated PHP 8.4 extension profile" || p[1].Name != "Alpine nginx vhost" || p[2].Name != "Remove PHP pool" {
		t.Fatalf("unexpected transition: %v", p)
	}
	planText := func(plan installer.Plan) string {
		var b strings.Builder
		for _, step := range plan {
			for _, a := range step.Actions {
				b.WriteString(a.Path + "\n" + a.Content + "\n" + strings.Join(a.Args, " ") + "\n")
			}
		}
		return b.String()
	}
	text := planText(p)
	for _, want := range []string{"php-profile-prepare", cur.PHPProfileDir() + "/conf.d", cur.PHPProfileSocket(), "-extension sqlite3=false", "pm = ondemand", "listen.owner = nginx", "listen.mode = 0660"} {
		if !strings.Contains(text, want) {
			t.Errorf("missing %s", want)
		}
	}
	if strings.Contains(p[0].Actions[0].Path, old.Name+".conf") {
		t.Fatal("profile must not overwrite shared pool")
	}
	back, err := AlpineChangePlan(cur, old, o)
	if err != nil || len(back) != 3 || back[2].Name != "Retire isolated PHP extension profile" {
		t.Fatalf("reset: %v %v", back, err)
	}
	remove, err := AlpineRemovePlan(cur, false)
	if err != nil || !strings.Contains(planText(remove), cur.PHPProfileName()) {
		t.Fatalf("remove: %v %v", remove, err)
	}
	bad := cur
	bad.PHPVersion = "5.6"
	if _, err := AlpinePlan(bad, o); err == nil {
		t.Fatal("compiled-in source runtime module override accepted")
	}
	legacy := old
	legacy.PHPVersion = "8.2"
	loader := legacy
	loader.PHPExtensions = map[string]bool{"ioncube": true}
	sourcePlan, err := AlpineChangePlan(legacy, loader, o)
	if err != nil {
		t.Fatal(err)
	}
	sourceText := planText(sourcePlan)
	for _, want := range []string{"/opt/mpn/php/8.2/sbin/php-fpm", "-extension ioncube=true", loader.PHPProfileSocket()} {
		if !strings.Contains(sourceText, want) {
			t.Errorf("missing legacy profile setting %s", want)
		}
	}
	reset, err := AlpineChangePlan(loader, legacy, o)
	if err != nil || !strings.Contains(planText(reset), loader.PHPProfileName()) {
		t.Fatalf("legacy profile reset: %v %v", reset, err)
	}
}
