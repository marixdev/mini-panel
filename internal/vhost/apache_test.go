package vhost

import (
	"mpn/internal/site"
	"strings"
	"testing"
)

func TestApacheProxiesPHPAndStaticThroughSameBackend(t *testing.T) {
	s := site.Site{Name: "alpha", User: "alpha", Root: "/home/alpha/htdocs", Kind: site.PHP, PHPVersion: "8.4", PHPBackend: "apache", Hostnames: []string{"alpha.example.com"}, App: "phpbb"}
	c, e := Render(s, Options{})
	if e != nil {
		t.Fatal(e)
	}
	if !strings.Contains(c, "proxy_pass http://unix:/run/mpn-apache-front/alpha.sock:;") {
		t.Fatal(c)
	}
	for _, bad := range []string{"fastcgi_pass", "try_files", "X-MPN-Front"} {
		if strings.Contains(c, bad) {
			t.Fatal("hybrid bypass", bad)
		}
	}
	if !strings.Contains(c, "/.well-known/acme-challenge/") {
		t.Fatal("ACME lost")
	}
}
