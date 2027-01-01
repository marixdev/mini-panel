package installer

import (
	"strings"
	"testing"
)

func TestAlpinePanelPlan(t *testing.T) {
	p, err := BuildAlpinePanel(alpineRelease, "/opt/test/mpn")
	if err != nil {
		t.Fatal(err)
	}
	s := p.String()
	for _, step := range p {
		for _, a := range step.Actions {
			s += "\n" + a.Content + "\n" + strings.Join(a.Args, " ")
		}
	}
	for _, want := range []string{"nginx=" + alpineNginxAPKVersion, "nginx-openrc=" + alpineNginxAPKVersion, "nginx/" + AlpineNginxCandidate, "rc-update -u", "rc-service mpn-root start", "rc-service mpn-web start", "supervise-daemon", "GOGC=50 GOMEMLIMIT=48MiB", "web openrc", "127.0.0.1:2610", "mpn-front", "rc-service mpn-ssh start", "ListenAddress 127.0.0.1", "Port 22022", "PermitRootLogin no", "AllowGroups mpn-site-ssh", "DisableForwarding yes", "proxy_set_header Upgrade $http_upgrade"} {
		if !strings.Contains(s, want) {
			t.Errorf("missing %q", want)
		}
	}
	for _, bad := range []string{"systemctl", "apt-get", "listen 2610"} {
		if strings.Contains(s, bad) {
			t.Errorf("unexpected %q", bad)
		}
	}
	if _, err := BuildAlpinePanel("ID=debian", "/opt/test/mpn"); err == nil {
		t.Fatal("accepted Debian")
	}
}

// Dependency discovery must not execute the runtime memory probe. Both
// services must be ordered before nginx; root only requires local storage.
func TestAlpinePanelServiceBootHooks(t *testing.T) {
	for _, service := range []string{alpineRootService, alpineWebService} {
		hook := strings.Index(service, "start_pre()")
		probe := strings.Index(service, "mpn_mem_kb=")
		if hook < 0 || probe < hook || !strings.Contains(service[:hook], "before nginx") {
			t.Fatalf("memory probe outside start_pre or missing frontend ordering: %s", service)
		}
	}
	if !strings.Contains(alpineRootService, "need localmount") || !strings.Contains(alpineWebService, "need mpn-root") {
		t.Fatal("missing startup dependencies")
	}
}

func TestAlpinePublicHTTPSPorts(t *testing.T) {
	config := "listen 0.0.0.0:2610 ssl;\nlisten [::]:2610 ssl;\nlisten 2611 ssl;\nlisten 127.0.0.1:2612 ssl;\nlisten [::1]:2613 ssl;\n# listen 9999 ssl;\nlisten 8080;"
	got := AlpinePublicHTTPSPorts(config)
	if len(got) != 3 || got[0] != 2610 || got[1] != 2610 || got[2] != 2611 {
		t.Fatalf("unexpected public HTTPS ports: %v", got)
	}
}
