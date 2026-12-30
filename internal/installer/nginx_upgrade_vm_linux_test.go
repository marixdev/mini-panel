//go:build linux

package installer

import (
	"context"
	"crypto/sha256"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"mpn/internal/distro"
	"mpn/internal/osinfo"
)

// Actual package changes and systemd restarts, only on the marked Debian
// QEMU guest. No fake package manager, no real VPS, no production data.
func TestNginxUpgradeRollbackBootedLab(t *testing.T) {
	if os.Getenv("MPN_NGINX_ROLLBACK_LAB") != "1" {
		t.Skip("requires disposable booted QEMU guest")
	}
	marker, err := os.ReadFile("/root/mpn-vm-lab/marker")
	host, hostErr := os.Hostname()
	if err != nil || hostErr != nil || string(marker) != "mpn-qemu-disposable\n" || host != "mpn-qemu-lab" || os.Geteuid() != 0 || runtime.GOARCH != "amd64" {
		t.Fatal("refusing mutation outside designated QEMU guest")
	}
	if _, err := os.Stat("/.dockerenv"); !os.IsNotExist(err) {
		t.Fatal("requires a booted guest, not a container")
	}
	raw, err := os.ReadFile("/etc/os-release")
	if err != nil {
		t.Fatal(err)
	}
	target, err := osinfo.Parse(string(raw))
	if err != nil || target.ID != "debian" || target.Codename != "trixie" {
		t.Fatal("requires Debian 13")
	}
	distro.SetForTest(distro.FromOSRelease(string(raw)))
	runCmd := func(args ...string) (string, error) {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
		defer cancel()
		b, err := exec.CommandContext(ctx, args[0], args[1:]...).CombinedOutput()
		t.Logf("%s: %s", args[0], b)
		return string(b), err
	}
	must := func(args ...string) string {
		t.Helper()
		b, err := runCmd(args...)
		if err != nil {
			t.Fatalf("%s failed: %v", args[0], err)
		}
		return b
	}
	run := func(a Action) {
		t.Helper()
		if a.Path != "" {
			if err := os.WriteFile(a.Path, []byte(a.Content), os.FileMode(a.Mode)); err != nil {
				t.Fatal(err)
			}
		} else {
			must(a.Args...)
		}
	}
	digest := func(path string) string {
		t.Helper()
		b, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		return fmt.Sprintf("%x", sha256.Sum256(b))
	}
	const oldVersion = "1.30.7" // v1.4.1
	const oldBase = "https://github.com/marixdev/mpn-packages/releases/download/nginx-1.30.7-r2"
	oldSums := map[string]string{
		ModPageSpeed:   "5190a76ae093e99a95417d6ce4fbb3639264721274bfd173e36f54b95d099ba1",
		ModModSecurity: "3e64fb1a0f4ea0521201f6cabeca87893ad04e8947060c44421c954ebaec6f92",
	}
	kinds := []string{ModPageSpeed, ModModSecurity}
	run(aptUpdate())
	run(aptInstall("ca-certificates", "curl"))
	// Reuse the real signed nginx.org setup, substituting the exact previously
	// released package version in this disposable fixture only.
	for _, a := range nginxInstallActions(target) {
		a.Content = strings.ReplaceAll(a.Content, NginxVersion, oldVersion)
		for i := range a.Args {
			a.Args[i] = strings.ReplaceAll(a.Args[i], NginxVersion, oldVersion)
		}
		run(a)
	}
	run(aptInstall("libmodsecurity3t64", "modsecurity-crs"))
	dir := distro.NginxModuleDir()
	for _, kind := range kinds {
		n := moduleNames[kind]
		file := n.file + "-trixie-nginx" + oldVersion + ".so"
		dest := filepath.Join(dir, n.so)
		run(Run("sh", "-c", fetchScript(oldBase+"/"+file, oldSums[kind], dest)))
		run(WriteFile(filepath.Join(nginxModulesEnabled, n.snippet), "load_module "+dest+";\n", 0644))
	}
	const config = "/etc/nginx/nginx.conf"
	body := fmt.Sprintf(`include %s/*.conf;
pid /run/nginx.pid;
error_log /var/log/nginx/error.log;
worker_processes 1;
events { worker_connections 32; }
http {
  access_log off;
  server {
    listen 127.0.0.1:18880;
    pagespeed off;
    modsecurity off;
    location / { return 200 "nginx-rollback-lab"; }
  }
}
`, nginxModulesEnabled)
	run(WriteFile(config, body, 0644))
	must("nginx", "-t")
	must("systemctl", "restart", "nginx")
	configSum := digest(config)
	probe := func(version string, sums map[string]string) {
		t.Helper()
		if got := NginxVersionOf(must("nginx", "-v")); got != version {
			t.Fatalf("nginx version %q, want %q", got, version)
		}
		must("nginx", "-t")
		must("systemctl", "is-active", "nginx")
		if !strings.Contains(must("apt-mark", "showhold"), "nginx") {
			t.Fatal("nginx hold was lost")
		}
		if digest(config) != configSum {
			t.Fatal("website nginx configuration changed")
		}
		for _, kind := range kinds {
			if got := digest(filepath.Join(dir, moduleNames[kind].so)); got != sums[kind] {
				t.Fatalf("module %s checksum %s, want %s", kind, got, sums[kind])
			}
		}
		client := &http.Client{Timeout: 2 * time.Second, Transport: &http.Transport{Proxy: nil}}
		for range 20 {
			resp, err := client.Get("http://127.0.0.1:18880/")
			if err == nil {
				b, readErr := io.ReadAll(io.LimitReader(resp.Body, 1024))
				resp.Body.Close()
				if readErr == nil && resp.StatusCode == http.StatusOK && string(b) == "nginx-rollback-lab" {
					return
				}
			}
			time.Sleep(500 * time.Millisecond)
		}
		t.Fatal("HTTP did not recover")
	}
	probe(oldVersion, oldSums)
	upgrade, err := NginxUpgradeActions(NginxUpgradeInput{Target: target, Running: oldVersion, Modules: kinds})
	if err != nil || len(upgrade) < 3 {
		t.Fatalf("upgrade plan: %v %v", upgrade, err)
	}
	for _, a := range upgrade[:len(upgrade)-2] {
		run(a)
	}
	// Inject a local broken staged module *after* normal checksum verification,
	// forcing a real nginx -t failure after the package has changed. The
	// production download path rejects corrupt bytes before mutation.
	bad := filepath.Join(nginxUpgradeBackup, "new", moduleNames[ModPageSpeed].so)
	if err := os.WriteFile(bad, []byte("intentional invalid ELF fixture\n"), 0644); err != nil {
		t.Fatal(err)
	}
	out, err := runCmd(upgrade[len(upgrade)-2].Args...)
	if err == nil || !strings.Contains(out, "Previous nginx and modules restored") {
		t.Fatalf("expected verified rollback, got %v: %s", err, out)
	}
	probe(oldVersion, oldSums)
	t.Log("NGINX_REAL_PACKAGE_ROLLBACK_PASS")
	// Normal retry downloads fresh, verified modules; both must load on the
	// new package and the existing website configuration must still work.
	for _, a := range upgrade {
		run(a)
	}
	newSums := map[string]string{}
	for _, kind := range kinds {
		newSums[kind] = moduleSums[kind]["trixie"]
	}
	probe(NginxVersion, newSums)
	t.Log("NGINX_REAL_PACKAGE_UPGRADE_PASS")
}
