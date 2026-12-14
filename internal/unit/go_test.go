package unit

import (
	"strings"
	"testing"

	"mpn/internal/site"
)

func TestGoUnitUsesWebsiteAccount(t *testing.T) {
	s := site.Site{
		Name: "go-app", Kind: site.Go, User: "go-app", Root: "/home/go-app/htdocs",
		Hostnames: []string{"go.example.com"}, NodePort: 20000, Entry: "app",
	}
	got, err := Go(s, 128)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"User=go-app", "NoNewPrivileges=yes", "MemoryMax=128M",
		"ExecStart=/home/go-app/htdocs/app",
	} {
		if !strings.Contains(got, want+"\n") {
			t.Errorf("missing %q in unit:\n%s", want, got)
		}
	}
	s.Entry = "../bin/app"
	if _, err := Go(s, 0); err == nil {
		t.Fatal("accepted an executable path outside the website")
	}
}
