package main

import (
	"strings"
	"testing"
)

func TestModernizeHTTP2(t *testing.T) {
	const old = "server {\n    listen 2610 ssl http2;\n    listen [::]:2610 ssl http2;\n    listen 8443 ssl http2;\n    listen [::]:8443 ssl http2;\n    server_name _;\n}\n"
	const unchanged = "server {\n    listen 443 ssl default_server;\n    # listen 443 ssl http2;\n}\n"
	got := modernizeHTTP2(old + unchanged)
	want := strings.ReplaceAll(old, " ssl http2;", " ssl;")
	want = strings.Replace(want, "    server_name", "    http2 on;\n    server_name", 1) + unchanged
	if got != want {
		t.Fatalf("migration mismatch:\n%s", got)
	}
	if modernizeHTTP2(got) != got {
		t.Fatal("HTTP/2 migration must be idempotent")
	}
}
