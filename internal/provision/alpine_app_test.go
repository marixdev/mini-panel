package provision

import (
	"strings"
	"testing"

	"mpn/internal/site"
	"mpn/internal/tune"
)

func TestAlpineAppRuntimePlans(t *testing.T) {
	for _, kind := range []site.Kind{site.Node, site.Python, site.Go} {
		s := site.Site{Name: "runtime", User: "runtime", Root: "/home/runtime/htdocs", Kind: kind, Hostnames: []string{"runtime.example.test"}}
		switch kind {
		case site.Node:
			s.NodeVersion, s.Entry = "24", "server.js"
		case site.Python:
			s.PyVersion, s.Entry = "3.14", "app.py"
		case site.Go:
			s.NodePort, s.Entry = 18083, "app"
		}
		o := Options{Profile: tune.New(tune.Input{RAMMB: 512, CPUs: 1})}
		plan, err := AlpinePlan(s, o)
		if err != nil {
			t.Fatal(err)
		}
		if len(plan) < 3 {
			t.Fatal("application service missing")
		}
		if script := alpineAppScript(s, o); !strings.Contains(script, "NoNewPrivs") || !strings.Contains(script, "id -u") {
			t.Fatal(script)
		}
		if init := alpineAppInit(s); !strings.Contains(init, "--reuid=runtime --regid=runtime --init-groups --no-new-privs") || !strings.Contains(init, "supervise-daemon") {
			t.Fatal(init)
		}
		if _, err := AlpineRemovePlan(s, true); err != nil {
			t.Fatal(err)
		}
		s.MemMB = 64
		if _, err := AlpinePlan(s, o); err == nil {
			t.Fatal("unsupported hard memory limit accepted")
		}
	}
}

func TestAlpineNodeVersionSelection(t *testing.T) {
	for _, v := range site.NodeVersions {
		s := site.Site{Name: "app", User: "app", Root: "/home/app/htdocs", Kind: site.Node, NodeVersion: v, Entry: "server.js", Hostnames: []string{"app.example.test"}}
		script := alpineAppScript(s, Options{Profile: tune.New(tune.Input{RAMMB: 512, CPUs: 1})})
		for _, want := range []string{"/opt/node/" + v + "/bin/node", "v" + v + ".*", "/usr/bin/node", "export PATH=", "exec \"$nodebin\" ./server.js"} {
			if !strings.Contains(script, want) {
				t.Errorf("Node %s: missing %q", v, want)
			}
		}
	}
}
