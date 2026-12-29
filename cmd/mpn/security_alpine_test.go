//go:build linux

package main

import (
	"strings"
	"testing"

	"mpn/internal/security"
)

func TestAlpineWAFConfiguration(t *testing.T) {
	nginx := "events {}\nhttp { include /etc/nginx/http.d/*.conf; }\n"
	panel := "server {\n    server_name localhost;\n}\n"
	for _, mode := range []string{security.ModeDetect, security.ModeBlock, security.ModeOff} {
		plan, err := alpineWAFConfig(mode, nginx, panel)
		if err != nil {
			t.Fatal(err)
		}
		files := map[string]string{}
		for _, step := range plan {
			for _, a := range step.Actions {
				if a.Args == nil {
					files[a.Path] = a.Content
				}
			}
		}
		if !strings.Contains(files[alpineWAFPanel], security.OffInclude) || !strings.HasPrefix(files[alpineWAFMain], alpineWAFInclude) {
			t.Fatal("panel exemption or top-level include missing")
		}
		if mode == security.ModeOff {
			if files[alpineWAFLoad] != "" || files[alpineWAFHook] != "" || files[security.OffFile] != "" {
				t.Fatal("off must unload module and clear rules")
			}
		} else {
			if !strings.Contains(files[alpineWAFLoad], alpineWAFModule) || files[security.OffFile] != security.OffContent {
				t.Fatal("missing module or exemption")
			}
			want := "DetectionOnly"
			if mode == security.ModeBlock {
				want = "On"
			}
			if !strings.Contains(files[security.MainConf], "SecRuleEngine "+want+"\n") {
				t.Fatal("wrong rule engine mode")
			}
		}
		nginx, panel = files[alpineWAFMain], files[alpineWAFPanel]
		if strings.Count(nginx, alpineWAFInclude) != 1 || strings.Count(panel, security.OffInclude) != 1 {
			t.Fatal("duplicate config include")
		}
	}
	if _, err := alpineWAFConfig("block", "events {}", panel); err == nil {
		t.Fatal("accepted unrecognized nginx layout")
	}
	if _, err := alpineWAFConfig("block", nginx, "server {}"); err == nil {
		t.Fatal("accepted panel without exemption anchor")
	}
	if _, err := alpineWAFConfig("bad", nginx, panel); err == nil {
		t.Fatal("accepted mode")
	}
}
