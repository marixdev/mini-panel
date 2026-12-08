package vhost

import (
	"strings"
	"testing"

	"mpn/internal/site"
)

func TestMailAutoconfigOnlyOnTLS(t *testing.T) {
	s := phpDomainSite(site.WWWWith, true)
	const path = "location = /.well-known/autoconfig/mail/config-v1.1.xml"
	plain, err := Render(s, Options{})
	if err != nil || strings.Contains(plain, path) {
		t.Fatalf("unexpected plain vhost: %v\n%s", err, plain)
	}
	tls, err := Render(s, Options{TLS: true, CertDir: "/etc/mpn/certs/blog"})
	if err != nil {
		t.Fatal(err)
	}
	_, https, ok := strings.Cut(tls, "listen 443 ssl http2;")
	if !ok || strings.Contains(strings.SplitN(tls, "listen 443 ssl http2;", 2)[0], path) ||
		strings.Count(https, path) != 2 || !strings.Contains(https, MailAutoconfigDir+"/$host.xml") {
		t.Fatalf("autoconfig must use the requested hostname on each TLS vhost:\n%s", tls)
	}
	for _, hostname := range []string{"www.example.com", "example.com"} {
		terminated := "server_name " + hostname + ";"
		location := "\n" + mailAutoconfigLocation
		if !strings.Contains(https, terminated+location) || strings.Contains(https, location+";") {
			t.Errorf("invalid HTTPS autoconfig placement for %s:\n%s", hostname, https)
		}
	}
}
