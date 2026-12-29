package ctl

import (
	"mpn/internal/resourceprofile"
	"reflect"
	"testing"
)

func TestExtensionRequestBoundary(t *testing.T) {
	r := Request{Op: "site.extensions", Site: "demo", PHP: "8.4", PHPExtensions: map[string]bool{"sqlite3": false, "ioncube": true}}
	a, err := r.Argv()
	if err != nil || !reflect.DeepEqual(a, []string{"site", "extensions", "-name", "demo", "-php", "8.4", "-extension", "ioncube=true", "-extension", "sqlite3=false", "-apply"}) {
		t.Fatalf("%v %v", a, err)
	}
	if ResourceAllowed(resourceprofile.Compact, r) {
		t.Fatal("compact host allowed independent master")
	}
	r.PHPExtensions = map[string]bool{"../../etc/passwd": true}
	if _, err := r.Argv(); err == nil {
		t.Fatal("arbitrary module path allowed")
	}
	r.PHPExtensions = nil
	if !ResourceAllowed(resourceprofile.Compact, r) {
		t.Fatal("reset should be allowed")
	}
}
