package provision

import (
	"strings"
	"testing"

	"mpn/internal/site"
	"mpn/internal/tune"
)

func TestAlpineSitePlan(t *testing.T) {
	s := site.Site{Name: "lab-php", User: "labphp", Kind: site.PHP, PHPVersion: "8.4", Root: "/home/labphp/htdocs", Hostnames: []string{"php.example.test"}}
	o := Options{Profile: tune.New(tune.Input{RAMMB: 512, CPUs: 1})}
	p, err := AlpinePlan(s, o)
	if err != nil { t.Fatal(err) }
	var text string
	for _, step := range p {
		for _, a := range step.Actions { text += a.Path + "\n" + a.Content + "\n" + strings.Join(a.Args, " ") + "\n" }
	}
	for _, want := range []string{"listen.owner = nginx", "listen.mode = 0660", "pm.max_children = 2", "disable_symlinks on from=/home", "/etc/nginx/http.d/mpn-site-lab-php.conf", "/etc/php84/php-fpm.d/mpn-site-lab-php.conf", "rc-service php-fpm84 restart", "rc-service nginx reload"} {
		if !strings.Contains(text, want) { t.Errorf("missing %q", want) }
	}
	if strings.Contains(text, "systemctl") { t.Fatal("systemd leaked into Alpine plan") }
	s.PHPVersion = "8.2"
	if _, err := AlpinePlan(s,o); err != nil { t.Fatal(err) }
	if !strings.HasPrefix(AlpinePoolPath(s), "/opt/mpn/php/8.2/") { t.Fatal("source PHP pool path") }
	s.PHPVersion = "7.5"
	if _, err := AlpinePlan(s,o); err == nil { t.Fatal("unsupported PHP version") }
	s.PHPVersion = "8.4"
	s.Root = "/etc"
	if _, err := AlpinePlan(s,o); err == nil { t.Fatal("unsafe document root") }
}

func TestAlpineTLSPlan(t *testing.T) {
	s := site.Site{Name: "lab-php", User: "labphp", Kind: site.PHP, PHPVersion: "8.4", Root: "/home/labphp/htdocs", Hostnames: []string{"php.example.test"}, TLS: true, SSLMode: site.SSLCustom}
	p, err := AlpineTLSPlan(s, []byte("test certificate"), []byte("test key"))
	if err != nil { t.Fatal(err) }
	var text string
	for _, step := range p {
		for _, a := range step.Actions { text += a.Path + "\n" + a.Content + "\n" + strings.Join(a.Args, " ") + "\n" }
	}
	for _, want := range []string{"listen 127.0.0.1:443 ssl", "return 301 https://php.example.test$request_uri", "privkey.pem", "fastcgi_param HTTPS", "rc-service nginx reload"} {
		if !strings.Contains(text, want) { t.Errorf("missing %q", want) }
	}
	if strings.Contains(text, "systemctl") { t.Fatal("systemd leaked into Alpine TLS") }
	s.AllowHTTP = true
	conf, err := AlpineVhost(s)
	if err != nil || strings.Contains(conf, "return 301") || !strings.Contains(conf, "listen 127.0.0.1:80;") { t.Fatalf("unexpected dual protocol: %v", err) }
	s.SSLMode = site.SSLLetsEncrypt
	if _, err := AlpineVhost(s); err == nil { t.Fatal("unported automatic TLS accepted") }
}
