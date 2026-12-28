package installer

import (
	"strings"
	"testing"
)

func TestAlpinePanelPlan(t *testing.T) {
	p, err := BuildAlpinePanel(alpineRelease, "/opt/test/mpn")
	if err != nil { t.Fatal(err) }
	s := p.String()
	for _, step := range p {
		for _, a := range step.Actions {
			s += "\n" + a.Content + "\n" + strings.Join(a.Args, " ")
		}
	}
	for _, want := range []string{"nginx="+alpineNginxAPKVersion, "nginx-openrc="+alpineNginxAPKVersion, "nginx/"+AlpineNginxCandidate, "rc-service mpn-root start", "rc-service mpn-web start", "supervise-daemon", "GOGC=50 GOMEMLIMIT=48MiB", "web openrc", "127.0.0.1:2610", "mpn-front", "rc-service mpn-ssh start", "ListenAddress 127.0.0.1", "Port 22022", "PermitRootLogin no", "AllowGroups mpn-site-ssh", "DisableForwarding yes", "proxy_set_header Upgrade $http_upgrade"} {
		if !strings.Contains(s, want) { t.Errorf("missing %q", want) }
	}
	for _, bad := range []string{"systemctl", "apt-get", "listen 2610"} {
		if strings.Contains(s, bad) { t.Errorf("unexpected %q", bad) }
	}
	if _, err := BuildAlpinePanel("ID=debian", "/opt/test/mpn"); err == nil {
		t.Fatal("accepted Debian")
	}
}
