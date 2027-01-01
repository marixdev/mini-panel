package installer

import (
	"strings"
	"testing"

	"mpn/internal/tune"
)

func TestAlpinePreviewPlan(t *testing.T) {
	plan, err := BuildAlpinePreview(alpineRelease, "/tmp/mpn", "8.2", "none", tune.New(tune.Input{RAMMB: 512, CPUs: 1}))
	if err != nil {
		t.Fatal(err)
	}
	var out strings.Builder
	for _, step := range plan {
		for _, action := range step.Actions {
			out.WriteString(action.Path + "\n" + action.Content + "\n" + strings.Join(action.Args, " ") + "\n")
		}
	}
	body := out.String()
	remove := strings.Index(body, "rm -f /etc/nginx/http.d/default.conf")
	start := strings.Index(body, "rc-service nginx start")
	public := strings.Index(body, AlpinePublicDefault)
	if remove < 0 || start < 0 || remove >= start || public < 0 || public >= start {
		t.Fatal("package default vhost must be removed before starting nginx")
	}
	for _, want := range []string{"listen 0.0.0.0:2610 ssl", "listen [::]:2610 ssl", "proxy_pass http://unix:/run/mpn-web/web.sock:", "ListenAddress 127.0.0.1", "access_log off", "/opt/mpn/php/8.2/", "https://127.0.0.1:2610/", "rc-service mpn-root status", AlpinePublicDefault, "listen 80 default_server;", "listen [::]:80 default_server;", "ssl_reject_handshake on;", "/etc/periodic/daily/mpn-ssl-renew"} {
		if !strings.Contains(body, want) {
			t.Errorf("missing %q", want)
		}
	}
	if strings.Contains(body, "listen 127.0.0.1:2610 ssl") || strings.Contains(body, "rc-service mpn-php82-fpm start") || strings.Contains(body, "rc-service nftables start") {
		t.Fatal("public panel must not use a loopback-only listener, start unused PHP or alter the firewall")
	}
}

func TestAlpinePreviewLoopbackOptIn(t *testing.T) {
	plan, err := BuildAlpinePreviewWithPanelAccess(alpineRelease, "/tmp/mpn", "none", "none", tune.New(tune.Input{RAMMB: 256, CPUs: 1}), true)
	if err != nil {
		t.Fatal(err)
	}
	for _, step := range plan {
		for _, a := range step.Actions {
			if a.Path != "/etc/nginx/http.d/01-mpn-panel-lab.conf" {
				continue
			}
			if !strings.Contains(a.Content, "listen 127.0.0.1:2610 ssl;") || strings.Contains(a.Content, "listen 0.0.0.0:2610") || strings.Contains(a.Content, "listen [::]:2610") {
				t.Fatal("explicit loopback mode must remain private")
			}
			return
		}
	}
	t.Fatal("missing panel configuration")
}
