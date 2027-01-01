package main

import "testing"

func TestAlpineFirewallForeignInput(t *testing.T) {
	for _, tc := range []struct{ raw, want string }{
		{`{"nftables":[{"chain":{"family":"inet","table":"mpn","hook":"input"}},{"chain":{"family":"ip","table":"other","hook":"forward"}}]}`, ""},
		{`{"nftables":[{"chain":{"family":"inet","table":"foreign","hook":"input"}}]}`, "inet foreign"},
		{`{"bad":true}`, "nftables ruleset unavailable"},
	} {
		if got := alpineInputConflict([]byte(tc.raw)); got != tc.want {
			t.Errorf("got %q, want %q", got, tc.want)
		}
	}
}
