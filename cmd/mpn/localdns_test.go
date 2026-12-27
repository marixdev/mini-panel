package main

import (
	"net"
	"os"
	"os/exec"
	"os/user"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"mpn/internal/distro"
	"mpn/internal/localdns"
)

func TestLocalDNSPlatform(t *testing.T) {
	for _, tc := range []struct {
		name                               string
		el                                 bool
		account, dir, cache, install, mode string
	}{
		{"debian", false, "bind", "/etc/bind/mpn", "/var/cache/bind", "apt-get install -y --no-install-recommends bind9 bind9-utils", "Type=notify"},
		{"enterprise-linux", true, "named", "/etc/named/mpn", "/var/named/slaves/mpn", "dnf install -y bind bind-utils policycoreutils", "Type=forking"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p := primaryDNSFor(tc.el)
			if p.account != tc.account || p.dir != tc.dir || p.cache != tc.cache ||
				strings.Join(p.install, " ") != tc.install || p.restoreLabels != tc.el {
				t.Fatalf("unexpected platform: %+v", p)
			}
			unit := p.unit()
			for _, want := range []string{tc.mode, "-u " + tc.account, "-c " + tc.dir + "/current/named.conf"} {
				if !strings.Contains(unit, want) {
					t.Fatalf("missing %q in %s", want, unit)
				}
			}
			if tc.el && (!strings.Contains(unit, "PIDFile="+p.pidFile) || !strings.Contains(unit, "restorecon /run/named")) {
				t.Fatalf("EL unit lacks PID file or SELinux restoration: %s", unit)
			}
			path, err := p.write(t.TempDir(), localdns.State{})
			if err != nil {
				t.Fatal(err)
			}
			content, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			pid := "none"
			if tc.el {
				pid = strconv.Quote(p.pidFile)
			}
			if !strings.Contains(string(content), "directory "+strconv.Quote(tc.cache)) ||
				!strings.Contains(string(content), "pid-file "+pid) {
				t.Fatalf("incorrect configuration: %s", content)
			}
		})
	}
}

func TestLocalDNSRestrictiveUmask(t *testing.T) {
	current, err := user.Current()
	if err != nil {
		t.Fatal(err)
	}
	group, err := user.LookupGroupId(current.Gid)
	if err != nil {
		t.Fatal(err)
	}
	for _, el := range []bool{false, true} {
		t.Run(strconv.FormatBool(el), func(t *testing.T) {
			p := primaryDNSFor(el)
			// The local test need not have either BIND system account installed.
			p.account = group.Name
			dir := t.TempDir()
			state := localdns.State{Zones: []localdns.Zone{{
				Name: "example.test", NS: "ns.example.test",
				Records: []localdns.Record{{Name: "ns", Type: "A", Value: "192.0.2.30", TTL: 60}},
			}}}
			checkMode := func(name string, want os.FileMode) {
				t.Helper()
				info, err := os.Stat(filepath.Join(dir, name))
				if err != nil {
					t.Fatal(err)
				}
				if info.Mode().Perm() != want {
					t.Fatalf("%s mode = %o, want %o", name, info.Mode().Perm(), want)
				}
			}
			old := syscall.Umask(0077)
			defer syscall.Umask(old)
			if _, err := p.write(dir, state); err != nil {
				t.Fatal(err)
			}
			checkMode("named.conf", 0644)
			checkMode("example.test.zone", 0644)
			c, _, err := state.EnrollAgent("192.0.2.20")
			if err != nil {
				t.Fatal(err)
			}
			dir = t.TempDir() // Every apply writes a fresh generation.
			if _, err := p.write(dir, state); err != nil {
				t.Fatal(err)
			}
			checkMode("named.conf", 0640)
			checkMode("example.test.zone", 0644)
			checkMode(c.Name+".zone", 0644)
		})
	}
}

func TestLocalDNSConfigAndAuthoritativeAnswer(t *testing.T) {
	p := primaryDNSFor(distro.IsEL())
	p.pidFile = "" // Smoke tests use foreground instances on ephemeral ports.
	check, err := exec.LookPath("named-checkconf")
	if err != nil {
		t.Skip("named-checkconf is not installed")
	}
	dir := t.TempDir()
	cache := dir
	var userArgs []string
	if os.Getenv("MPN_DNS_BIND_SYSTEM_PATHS") == "1" {
		dir, err = os.MkdirTemp(filepath.Dir(p.dir), "mpn-ci-")
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { os.RemoveAll(dir) })
		if err := os.Chmod(dir, 0755); err != nil {
			t.Fatal(err)
		}
		cache = p.cache
		if p.restoreLabels {
			cache = filepath.Dir(cache)
		}
		userArgs = []string{"-u", p.account}
	}
	state := localdns.State{Zones: []localdns.Zone{
		{Name: "example.test", NS: "ns1.example.test", SecondaryNS: "ns2.example.net", Secondary: "192.0.2.20", Serial: 3, Records: []localdns.Record{
			{Name: "ns1", Type: "A", Value: "192.0.2.10", TTL: 3600},
			{Name: "@", Type: "A", Value: "192.0.2.30", TTL: 300},
			{Name: "verify", Type: "TXT", Value: "value\"\n$INCLUDE /etc/shadow", TTL: 300},
		}},
		{Name: "secondary.test", Primary: "192.0.2.15", Serial: 9},
	}}
	p.cache = cache
	path, err := p.write(dir, state)
	if err != nil {
		t.Fatal(err)
	}
	// Unprivileged smoke tests use a local cache rather than the system cache.
	config, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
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

func TestLocalDNSAgentTransfersCatalogAndMember(t *testing.T) {
	if os.Getenv("MPN_DNS_BIND_SYSTEM_PATHS") != "1" {
		t.Skip("requires packaged BIND and its system configuration directories")
	}
	p := primaryDNSFor(distro.IsEL())
	p.pidFile = ""
	const loopback = "127.0.0.1"
	dig := func(port string, args ...string) string {
		out, _ := exec.Command("dig", append([]string{"@" + loopback, "-p", port, "+time=1", "+tries=1"}, args...)...).CombinedOutput()
		return string(out)
	}
	freePort := func() string {
		ln, err := net.Listen("tcp", loopback+":0")
		if err != nil {
			t.Fatal(err)
		}
		port := strconv.Itoa(ln.Addr().(*net.TCPAddr).Port)
		ln.Close()
		return port
	}
	tempDir := func(parent string) string {
		dir, err := os.MkdirTemp(parent, "mpn-dns-ci-")
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { os.RemoveAll(dir) })
		return dir
	}
	update := func(path, text string, mode os.FileMode) {
		if err := os.WriteFile(path, []byte(text), mode); err != nil {
			t.Fatal(err)
		}
	}
	begin := func(conf, port string) *os.File {
		log, err := os.CreateTemp(t.TempDir(), "named-log")
		if err != nil {
			t.Fatal(err)
		}
		cmd := exec.Command("named", "-f", "-g", "-u", p.account, "-n", "1", "-p", port, "-c", conf)
		cmd.Stdout, cmd.Stderr = log, log
		if err := cmd.Start(); err != nil {
			log.Close()
			t.Fatal(err)
		}
		t.Cleanup(func() {
			cmd.Process.Kill()
			cmd.Wait()
			log.Close()
		})
		return log
	}

	primaryPort, secondaryPort := freePort(), freePort()
	for primaryPort == secondaryPort {
		secondaryPort = freePort()
	}
	primaryDir, agentDir := tempDir(filepath.Dir(p.dir)), tempDir(filepath.Dir(p.dir))
	if p.restoreLabels {
		p.cache = filepath.Dir(p.cache)
	}
	cache := tempDir(p.cache)
	for _, dir := range []string{primaryDir, agentDir} {
		if err := os.Chmod(dir, 0755); err != nil {
			t.Fatal(err)
		}
	}
	if out, err := exec.Command("chown", p.account+":"+p.account, cache).CombinedOutput(); err != nil {
		t.Fatalf("prepare secondary BIND cache: %v %s", err, out)
	}
	state := localdns.State{Zones: []localdns.Zone{{
		Name: "catalog-member.test", NS: "ns.example.net", Secondary: loopback, Serial: 2,
		Records: []localdns.Record{{Name: "@", Type: "A", Value: "192.0.2.50", TTL: 60}},
	}}}
	c, _, err := state.EnrollAgent(loopback)
	if err != nil {
		t.Fatal(err)
	}
	c.Serial = 1
	state.Catalogs[loopback] = c
	primary, err := p.write(primaryDir, state)
	if err != nil {
		t.Fatal(err)
	}
	confine := func(text string) string {
		return strings.NewReplacer("listen-on { any; };", "listen-on { "+loopback+"; };",
			"listen-on-v6 { any; };", "listen-on-v6 { none; };").Replace(text)
	}
	contents, err := os.ReadFile(primary)
	if err != nil {
		t.Fatal(err)
	}
	agent, err := (localdns.Enrollment{Catalog: c.Name, Secret: c.Secret, Primary: loopback}).AgentConfig(cache, "")
	if err != nil {
		t.Fatal(err)
	}
	agent = strings.ReplaceAll(agent, loopback+" key", loopback+" port "+primaryPort+" key")
	secondary := filepath.Join(agentDir, "named.conf")
	update(primary, confine(string(contents)), 0640)
	update(secondary, confine(agent), 0644)
	primaryLog := begin(primary, primaryPort)
	for deadline := time.Now().Add(5 * time.Second); time.Now().Before(deadline); time.Sleep(100 * time.Millisecond) {
		if strings.TrimSpace(dig(primaryPort, "+short", "catalog-member.test", "A")) == "192.0.2.50" {
			break
		}
	}
	secondaryLog := begin(secondary, secondaryPort)
	for deadline := time.Now().Add(15 * time.Second); time.Now().Before(deadline); time.Sleep(200 * time.Millisecond) {
		if strings.TrimSpace(dig(secondaryPort, "+short", "catalog-member.test", "A")) == "192.0.2.50" {
			if out := dig(primaryPort, c.Name, "AXFR"); !strings.Contains(out, "Transfer failed") {
				t.Fatalf("unkeyed catalog transfer was not refused: %s", out)
			}
			return
		}
	}
	pLog, _ := os.ReadFile(primaryLog.Name())
	sLog, _ := os.ReadFile(secondaryLog.Name())
	t.Fatalf("secondary did not load its catalog member\nPRIMARY\n%s\nSECONDARY\n%s", pLog, sLog)
}
