package provision

import (
	"mpn/internal/site"
	"strings"
	"testing"
)

func TestApacheHasPrivatePHPAndIsReadyBeforeFrontSwitch(t *testing.T) {
	s := base(site.PHP)
	s.PHPVersion = "8.4"
	s.PHPBackend = "apache"
	p, e := Plan(s, opts)
	if e != nil {
		t.Fatal(e)
	}
	text := p.String()
	for _, want := range []string{"listen.owner = demo", "listen.mode = 0600", "listen = /run/php/demo.apache.sock", "proxy:unix:/run/php/demo.apache.sock", "apache2-bin", "mpn-apache-demo.service", "mpn-apache-front-demo.socket"} {
		// Plan.String hides file content; inspect writes too.
		found := strings.Contains(text, want)
		for _, step := range p {
			for _, a := range step.Actions {
				found = found || strings.Contains(a.Content, want)
			}
		}
		if !found {
			t.Fatal("missing", want)
		}
	}
	if strings.Index(text, "is-active --quiet mpn-apache-demo.service") > strings.Index(text, "write /etc/nginx/sites-enabled/demo.conf") {
		t.Fatal("nginx switches before backend readiness")
	}
	old := s
	s.PHPBackend = "nginx"
	p, e = ChangePlan(old, s, opts)
	if e != nil {
		t.Fatal(e)
	}
	text = p.String()
	if strings.Index(text, "stop isolated Apache") < strings.Index(text, "nginx vhost") {
		t.Fatal("backend stopped before front switch")
	}
}

func TestWebmailRoutingDoesNotRestartApache(t *testing.T) {
	s := base(site.PHP)
	s.PHPVersion = "8.4"
	s.PHPBackend = "apache"
	s.TLS = true
	s.Webmail = true
	plan, err := NginxVhostPlan(s, "")
	if err != nil {
		t.Fatal(err)
	}
	if len(plan) != 1 || strings.Contains(plan.String(), "systemctl restart") {
		t.Fatal(plan)
	}
	config := fileWritten(plan, "/etc/nginx/sites-enabled/"+s.Name+".conf")
	if !strings.Contains(config, "/webmail/") || !strings.Contains(config, site.ApacheSocket(s.Name)) {
		t.Fatal("expected webmail and Apache routes in the same vhost")
	}
}
