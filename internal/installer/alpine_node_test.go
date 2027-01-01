package installer

import (
	"strings"
	"testing"

	"mpn/internal/site"
)

func TestAlpineNodePlans(t *testing.T) {
	for _, major := range site.NodeVersions {
		if !AlpineNodeAvailable(major) {
			continue
		}
		p, err := AlpineNodePlan(major)
		if err != nil {
			t.Fatal(err)
		}
		var text strings.Builder
		for _, step := range p {
			for _, a := range step.Actions {
				text.WriteString(strings.Join(a.Args, " "))
			}
		}
		body := text.String()
		for _, want := range []string{"alpine-node-3.25-rc1", "/opt/node", "sha256sum -c -", "libstdc++", "node-" + major + "-alpine3.25", "npm", "ln -s"} {
			if !strings.Contains(body, want) {
				t.Errorf("Node %s: plan lacks %q", major, want)
			}
		}
		if strings.Contains(body, "nodejs~") || strings.Contains(body, "systemctl") {
			t.Fatal("incorrect native install path")
		}
	}
	if _, err := AlpineNodePlan("25"); err == nil {
		t.Fatal("unoffered major accepted")
	}
}
