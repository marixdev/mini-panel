package unit

import (
	"strings"
	"testing"

	"mpn/internal/site"
)

func TestGoUnitUsesWebsiteAccountAndBenixOrigin(t *testing.T) {
	s := site.Site{
		Name: "benix-app", Kind: site.Go, User: "benix-app", Root: "/home/benix-app/htdocs",
		Hostnames: []string{"benix.app"}, NodePort: 20000, Entry: "benix-server", App: "benix",
	}
	got, err := Go(s, 128)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"User=benix-app", "NoNewPrivileges=yes", "MemoryMax=128M",
		"ExecStart=/home/benix-app/htdocs/benix-server --listen 127.0.0.1:20000 --origin https://benix.app --db /home/benix-app/.benix/benix.sqlite",
	} {
		if !strings.Contains(got, want+"\n") {
			t.Errorf("missing %q in unit:\n%s", want, got)
		}
	}
	s.Entry = "../bin/benix-server"
	if _, err := Go(s, 0); err == nil {
		t.Fatal("accepted an executable path outside the website")
	}
}
