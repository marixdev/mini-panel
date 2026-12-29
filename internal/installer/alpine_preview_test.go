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
	if remove < 0 || start < 0 || remove >= start {
		t.Fatal("package default vhost must be removed before starting nginx")
	}
	for _, want := range []string{"listen 127.0.0.1:2610 ssl", "/opt/mpn/php/8.2/", "https://127.0.0.1:2610/", "rc-service mpn-root status"} {
		if !strings.Contains(body, want) {
			t.Errorf("missing %q", want)
		}
	}
	if strings.Contains(body, "rc-service mpn-php82-fpm start") || strings.Contains(body, "rc-service nftables start") {
		t.Fatal("preview must not start unused legacy PHP or alter the firewall")
	}
}
