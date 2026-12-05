package apache

import (
	"mpn/internal/site"
	"strings"
	"testing"
)

func sample() site.Site {
	return site.Site{Name: "alpha", User: "alpha", Kind: site.PHP, Root: "/home/alpha/htdocs", Hostnames: []string{"alpha.example.com"}, PHPVersion: "8.4", PHPBackend: "apache"}
}
func TestIsolatedBackendHasNoSharedCredentialOrHostListener(t *testing.T) {
	s := sample()
	c, e := Config(s)
	if e != nil {
		t.Fatal(e)
	}
	for _, bad := range []string{"X-MPN-Front", "Require env", "AllowOverride All", "proxy_http_module", "php_module"} {
		if strings.Contains(c, bad) {
			t.Fatal("unsafe config", bad)
		}
	}
	// A front-door Location rule must never replace an application's directory authorization.
	body := c[strings.Index(c, "ServerName alpha.example.com\n    ServerAlias"):]
	if strings.Contains(body, "<Location") {
		t.Fatal("site-wide Location authorization overrides .htaccess")
	}
	for _, want := range []string{"PrivateNetwork=yes", "User=alpha", "ProtectHome=tmpfs", "BindReadOnlyPaths=/home/alpha", "CapabilityBoundingSet=", "MemoryMax=128M"} {
		if !strings.Contains(Service(s), want) {
			t.Fatal("missing isolation", want)
		}
	}
	for _, want := range []string{"SocketUser=root", "SocketMode=0660", "/run/mpn-apache-front/alpha.sock"} {
		if !strings.Contains(Socket(s), want) {
			t.Fatal("missing front gate", want)
		}
	}
	if !strings.Contains(ProxyService(s), "JoinsNamespaceOf="+Unit(s)) {
		t.Fatal("proxy does not join private network")
	}
}

func TestServiceStartsWithSystemdJournalAndPHPDependency(t *testing.T) {
	s := sample()
	config, err := Config(s)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(config, "ErrorLog syslog:local6\n") {
		t.Fatal("Apache needs a log destination it can open under systemd")
	}
	for _, want := range []string{
		"After=php8.4-fpm.service\n",
		"Wants=php8.4-fpm.service\n",
		"ConditionPathExists=" + ConfigPath(s) + "\n",
	} {
		if !strings.Contains(Service(s), want) {
			t.Errorf("missing service requirement %q", want)
		}
	}
}
