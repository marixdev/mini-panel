package main

import "testing"

func TestEconomyCacheDefault(t *testing.T) {
	for _, tc := range []struct{ ram, want int }{{448, 32}, {512, 32}, {767, 32}, {768, 64}, {1024, 64}} {
		if got := cacheMemoryDefault(tc.ram); got != tc.want {
			t.Errorf("ram %d: %d != %d", tc.ram, got, tc.want)
		}
	}
}
