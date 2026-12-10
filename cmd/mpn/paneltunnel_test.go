package main

import (
	"strings"
	"testing"

	"mpn/internal/installer"
)

func TestAddPanelTunnelIncludePreservesExistingListeners(t *testing.T) {
	const conf = `server {
    listen 8443 ssl;
    listen 2610 ssl;
    server_name _;
    location / {
        proxy_set_header X-Real-IP $remote_addr;
    }
}
`
	got, err := addPanelTunnelInclude(conf)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"listen 8443 ssl;", "listen 2610 ssl;", "include " + installer.PanelTunnelInclude + ";", `proxy_set_header CF-Connecting-IP "";`} {
		if !strings.Contains(got, want) {
			t.Errorf("migrated config needs %q", want)
		}
	}
	again, err := addPanelTunnelInclude(got)
	if err != nil || got != again {
		t.Fatal("nginx configuration migration must be idempotent")
	}
}
