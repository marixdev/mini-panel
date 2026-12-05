package backup

import (
	"mpn/internal/site"
	"strings"
	"testing"
)

func TestApacheBackupCannotSilentlyRestoreIntoNginx(t *testing.T) {
	m := Manifest{Site: "alpha", Stamp: "20261205-120000", Files: true, PHPBackend: "apache"}
	parsed, e := ParseManifest(m.String())
	if e != nil || parsed.PHPBackend != "apache" {
		t.Fatalf("%+v %v", parsed, e)
	}
	s := site.Site{Name: "alpha", User: "alpha", Root: "/home/alpha/htdocs", Kind: site.PHP, PHPVersion: "8.4", Hostnames: []string{"alpha.example.com"}}
	if _, e = RestorePlan(s, parsed, true, nil, ""); e == nil || !strings.Contains(e.Error(), "requires Apache") {
		t.Fatal("restore silently drops htaccess", e)
	}
	s.PHPBackend = "apache"
	if _, e = RestorePlan(s, parsed, true, nil, ""); e != nil {
		t.Fatal(e)
	}
	p, e := CreatePlan(s, m.Stamp, nil, "")
	if e != nil || !strings.Contains(p.String(), "-php-backend apache") {
		t.Fatal("backup seal loses backend", e)
	}
}
