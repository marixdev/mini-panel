package web

import (
	"context"
	"net/netip"
	"testing"
)

func TestWebsiteSpeedProbeOnlyAllowsPublicAddresses(t *testing.T) {
	for address, want := range map[string]bool{
		"127.0.0.1": false, "10.0.0.1": false, "169.254.169.254": false,
		"100.100.100.200": false, "::ffff:192.168.0.1": false, "fe80::1": false,
		"64:ff9b::a00:1": false, "1.1.1.1": true, "2606:4700:4700::1111": true,
	} {
		if got := publicProbeIP(netip.MustParseAddr(address)); got != want {
			t.Errorf("publicProbeIP(%s) = %t, want %t", address, got, want)
		}
	}
	if _, err := probeWebsite(context.Background(), "http://127.0.0.1/"); err == nil {
		t.Fatal("probe accepted a loopback target")
	}
}
