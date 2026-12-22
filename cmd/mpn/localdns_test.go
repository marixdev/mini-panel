package main

import (
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"mpn/internal/localdns"
)

func TestLocalDNSConfigAndAuthoritativeAnswer(t *testing.T) {
	check, err := exec.LookPath("named-checkconf")
	if err != nil {
		t.Skip("named-checkconf is not installed")
	}
	dir := t.TempDir()
	cache := dir
	var userArgs []string
	if os.Getenv("MPN_DNS_BIND_SYSTEM_PATHS") == "1" {
		dir, err = os.MkdirTemp("/etc/bind", "mpn-ci-")
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { os.RemoveAll(dir) })
		if err := os.Chmod(dir, 0755); err != nil {
			t.Fatal(err)
		}
		cache = "/var/cache/bind"
		userArgs = []string{"-u", "bind"}
	}
	state := localdns.State{Zones: []localdns.Zone{
		{Name: "example.test", NS: "ns1.example.test", SecondaryNS: "ns2.example.net", Secondary: "192.0.2.20", Serial: 3, Records: []localdns.Record{
			{Name: "ns1", Type: "A", Value: "192.0.2.10", TTL: 3600},
			{Name: "@", Type: "A", Value: "192.0.2.30", TTL: 300},
			{Name: "verify", Type: "TXT", Value: "value\"\n$INCLUDE /etc/shadow", TTL: 300},
		}},
		{Name: "secondary.test", Primary: "192.0.2.15", Serial: 9},
	}}
	path, err := writeLocalDNS(dir, state)
	if err != nil {
		t.Fatal(err)
	}
	// Unprivileged smoke tests use a local cache rather than the system cache.
	config, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	config = []byte(strings.Replace(string(config), "/var/cache/bind", cache, 1))
	if err := os.WriteFile(path, config, 0644); err != nil {
		t.Fatal(err)
	}
	if out, err := exec.Command(check, "-z", path).CombinedOutput(); err != nil {
		t.Fatalf("BIND rejected generated config: %v\n%s", err, out)
	}
	named, err := exec.LookPath("named")
	if err != nil {
		return
	}
	dig, err := exec.LookPath("dig")
	if err != nil {
		return
	}
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	port := strings.Split(listener.Addr().String(), ":")[1]
	listener.Close()
	conf := strings.Replace(string(config), "listen-on { any; };", "listen-on { 127.0.0.1; };", 1)
	conf = strings.Replace(conf, "listen-on-v6 { any; };", "listen-on-v6 { none; };", 1)
	conf = strings.Replace(conf, "primaries { 192.0.2.15; };", "primaries { 127.0.0.1 port 1; };", 1)
	if err := os.WriteFile(path, []byte(conf), 0644); err != nil {
		t.Fatal(err)
	}
	log, err := os.Create(filepath.Join(dir, "named.log"))
	if err != nil {
		t.Fatal(err)
	}
	defer log.Close()
	server := exec.Command(named, append([]string{"-g", "-n", "1", "-p", port, "-c", path}, userArgs...)...)
	server.Stdout, server.Stderr = log, log
	if err := server.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() {
		server.Process.Kill()
		server.Wait()
	}()
	query := func(args ...string) string {
		base := []string{"@127.0.0.1", "-p", port, "+time=1", "+tries=1"}
		out, _ := exec.Command(dig, append(base, args...)...).CombinedOutput()
		return string(out)
	}
	var out string
	for deadline := time.Now().Add(5 * time.Second); time.Now().Before(deadline); time.Sleep(100 * time.Millisecond) {
		out = query("example.test", "A")
		if strings.Contains(out, "flags: qr aa;") || strings.Contains(out, "flags: qr aa rd;") {
			break
		}
	}
	if !strings.Contains(out, "192.0.2.30") || !strings.Contains(out, " aa") {
		log, _ := os.ReadFile(log.Name())
		if os.Getenv("MPN_DNS_REQUIRE_LISTENER") != "1" && strings.Contains(string(log), "not listening on any interfaces") && strings.Contains(string(log), "unable to open route socket: permission denied") {
			t.Skip("BIND configuration validated; this environment blocks interface discovery")
		}
		t.Fatalf("authoritative answer missing: %s\n%s", out, log)
	}
	if out := query("+tcp", "+short", "example.test", "A"); strings.TrimSpace(out) != "192.0.2.30" {
		t.Fatalf("TCP response: %s", out)
	}
	if out := query("outside.test", "A"); !strings.Contains(out, "REFUSED") {
		t.Fatalf("recursive query was not refused: %s", out)
	}
	if out := query("example.test", "AXFR"); !strings.Contains(out, "Transfer failed") {
		t.Fatalf("unexpected zone transfer result: %s", out)
	}
}
