package store

import (
	"maps"
	"mpn/internal/site"
	"path/filepath"
	"testing"
)

func TestExtensionOverridesRoundTrip(t *testing.T) {
	st, err := Open(filepath.Join(t.TempDir(), "store.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	s := site.Site{Name: "demo", User: "demo", Root: "/home/demo/htdocs", Kind: site.PHP, PHPVersion: "8.4", Hostnames: []string{"demo.example.com"}, PHPExtensions: map[string]bool{"sqlite3": false, "ioncube": true}}
	if err := st.AddSite(s); err != nil {
		t.Fatal(err)
	}
	got, err := st.GetSite("demo")
	if err != nil || !maps.Equal(got.PHPExtensions, s.PHPExtensions) {
		t.Fatalf("%+v %v", got, err)
	}
	id := got.Generation
	got.PHPExtensions = nil
	if err := st.UpdateSite(got); err != nil {
		t.Fatal(err)
	}
	got, err = st.GetSite("demo")
	if err != nil || len(got.PHPExtensions) != 0 || got.Generation != id {
		t.Fatalf("%+v %v", got, err)
	}
}
