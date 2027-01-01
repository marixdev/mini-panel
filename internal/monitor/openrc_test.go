package monitor

import "testing"

func TestOpenRCExitState(t *testing.T) {
	for code, want := range map[int]string{0: "active", 3: "inactive", 16: "inactive", 4: "deactivating", 8: "activating", 32: "failed", 1: "unavailable", -1: "unavailable"} {
		if got := openRCExitState(code); got != want {
			t.Errorf("code %d: got %q want %q", code, got, want)
		}
	}
}
