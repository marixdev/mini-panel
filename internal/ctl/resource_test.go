package ctl

import (
	"mpn/internal/resourceprofile"
	"testing"
)

func TestResourceAllowed(t *testing.T) {
	for _, r := range []Request{{Op: "services.install", SvcKey: "mariadb"}, {Op: "scan.enable"}, {Op: "mail.enable"}, {Op: "site.add", Kind: "node"}, {Op: "site.set", Kind: "php", PHPBackend: "apache"}, {Op: "app.install"}, {Op: "db.add"}} {
		if ResourceAllowed(resourceprofile.Tiny, r) || ResourceAllowed(resourceprofile.Compact, r) || !ResourceAllowed(resourceprofile.Full, r) {
			t.Errorf("bad policy for %+v", r)
		}
	}
	php := Request{Op: "services.install", SvcKey: "php-8.4"}
	if ResourceAllowed(resourceprofile.Tiny, php) || !ResourceAllowed(resourceprofile.Compact, php) {
		t.Fatal("PHP policy")
	}
	if !ResourceAllowed(resourceprofile.Tiny, Request{Op: "site.add", Kind: "static"}) {
		t.Fatal("static denied")
	}
}
