//go:build linux

package installer

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"mpn/internal/distro"
	"mpn/internal/osinfo"
)

// This changes system packages only inside an explicitly designated disposable
// root Docker container; ordinary Go tests must never execute the installer.
func TestNginxCandidatePackagesLab(t *testing.T) {
	if os.Getenv("MPN_NGINX_PACKAGE_LAB") != "1" {
		t.Skip("requires disposable nginx package container")
	}
	if _, err := os.Stat("/.dockerenv"); err != nil || os.Geteuid() != 0 {
		t.Fatal("refusing package mutation outside root Docker lab")
	}
	raw, err := os.ReadFile("/etc/os-release")
	if err != nil {
		t.Fatal(err)
	}
	target, err := osinfo.Parse(string(raw))
	if err != nil {
		t.Fatal(err)
	}
	if target.Codename != os.Getenv("MPN_NGINX_CODENAME") {
		t.Fatal("unexpected image distribution")
	}
	distro.SetForTest(distro.FromOSRelease(string(raw)))
	run := func(acts []Action) {
		t.Helper()
		for _, a := range acts {
			if a.Path != "" {
				if err := os.WriteFile(a.Path, []byte(a.Content), os.FileMode(a.Mode)); err != nil {
					t.Fatal(err)
				}
				continue
			}
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
			cmd := exec.CommandContext(ctx, a.Args[0], a.Args[1:]...)
			cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
			err := cmd.Run()
			cancel()
			if err != nil {
				t.Fatalf("package lab action %s failed: %v", a.Args[0], err)
			}
		}
	}
	if target.EL() {
		run([]Action{Run("dnf", "-y", "install", "ca-certificates", "tar", "gzip")})
		run(elNginxInstallActions())
	} else {
		run([]Action{aptUpdate(), aptInstall("ca-certificates", "curl")})
		run(nginxInstallActions(target))
	}
	ver, err := exec.Command("nginx", "-v").CombinedOutput()
	if err != nil || NginxVersionOf(string(ver)) != NginxVersion || DistroNginx(string(ver)) {
		t.Fatalf("unexpected nginx version: %s %v", ver, err)
	}
	page, err := moduleActions(target, ModPageSpeed)
	if err != nil {
		t.Fatal(err)
	}
	run(page)
	waf, err := WAFPackagesPlan(target, string(ver))
	if err != nil {
		t.Fatal(err)
	}
	for _, step := range waf {
		run(step.Actions)
	}
	// Both release files are actually loaded into the package's binary, and
	// their respective directives must parse. Use an isolated listener.
	dir := t.TempDir()
	config := filepath.Join(dir, "nginx.conf")
	contents := fmt.Sprintf(`include %s/*.conf;
pid %s/nginx.pid;
error_log stderr;
worker_processes 1;
events { worker_connections 32; }
http {
  access_log off;
  server {
    listen 127.0.0.1:18880;
    pagespeed off;
    modsecurity off;
    location / { return 200 "nginx-candidate-ok"; }
  }
}
`, nginxModulesEnabled, dir)
	if err := os.WriteFile(config, []byte(contents), 0600); err != nil {
		t.Fatal(err)
	}
	if out, err := exec.Command("nginx", "-t", "-c", config).CombinedOutput(); err != nil {
		t.Fatalf("module ABI/configuration test: %v %s", err, out)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	cmd := exec.CommandContext(ctx, "nginx", "-c", config, "-g", "daemon off;")
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() { cancel(); _ = cmd.Wait() }()
	client := &http.Client{Timeout: 2 * time.Second, Transport: &http.Transport{Proxy: nil}}
	for i := 0; i < 20; i++ {
		resp, err := client.Get("http://127.0.0.1:18880/")
		if err == nil {
			body, e := io.ReadAll(io.LimitReader(resp.Body, 1024))
			resp.Body.Close()
			if e == nil && resp.StatusCode == http.StatusOK && strings.TrimSpace(string(body)) == "nginx-candidate-ok" {
				t.Logf("NGINX_CANDIDATE_PACKAGE_PASS %s %s", target.Codename, NginxVersion)
				return
			}
		}
		time.Sleep(500 * time.Millisecond)
	}
	t.Fatal("candidate nginx failed the loopback HTTP smoke test")
}
