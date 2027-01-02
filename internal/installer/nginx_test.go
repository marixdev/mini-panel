package installer

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestNginxStepClosesUnknownHosts(t *testing.T) {
	p, err := Build(opts("", 1024))
	if err != nil {
		t.Fatal(err)
	}
	out := p.String()
	for _, want := range []string{"rm -f /etc/nginx/sites-enabled/default", "write /etc/nginx/conf.d/00-default.conf"} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q:\n%s", want, out)
		}
	}
	// The catch-all must exist before nginx -t runs, or a clash would only show up at reload.
	if strings.Index(out, "00-default.conf") > strings.Index(out, "run   nginx -t") {
		t.Error("default server must be written before nginx -t")
	}
	if strings.Contains(defaultServer, "return 444;") || strings.Count(defaultServer, "include /etc/nginx/mpn-default-page.conf;") != 2 {
		t.Error("both default servers must answer with the page, not close the connection")
	}
	// The page and its configuration are written before the server that includes them, or nginx -t would fail.
	for _, f := range []string{"write " + defaultPageDir + "/index.html", "write /etc/nginx/mpn-default-page.conf"} {
		if i := strings.Index(out, f); i < 0 || i > strings.Index(out, "00-default.conf") {
			t.Errorf("%q must be written before 00-default.conf", f)
		}
	}
	// The catch-all serves only its own folder: no site's files, no PHP, and only reading.
	for _, want := range []string{"root " + defaultPageDir + ";", "try_files /index.html =404;", "limit_except GET { deny all; }", "default-src 'none'"} {
		if !strings.Contains(defaultPageConf, want) {
			t.Errorf("default page configuration lacks %q", want)
		}
	}
	if strings.Contains(defaultPageConf, "fastcgi") || strings.Contains(defaultPageConf, "proxy_pass") {
		t.Error("the default page must be static")
	}
	if !strings.Contains(defaultPage, "<title>") || strings.Contains(defaultPage, "src=\"http") {
		t.Error("the default page must be a complete page that loads nothing")
	}
}

func TestNginxOrgKeyringReadableWithRestrictiveUmask(t *testing.T) {
	if _, err := exec.LookPath("sh"); err != nil {
		t.Skip("requires POSIX shell")
	}
	dir := t.TempDir()
	bin := filepath.Join(dir, "bin")
	if err := os.Mkdir(bin, 0755); err != nil {
		t.Fatal(err)
	}
	fakeCurl := "#!/bin/sh\nwhile [ \"$#\" -gt 0 ]; do\n  if [ \"$1\" = -o ]; then printf 'test-public-key' > \"$2\"; exit; fi\n  shift\ndone\nexit 1\n"
	fakeGPG := "#!/bin/sh\ncase \"$*\" in\n  *--show-keys*) printf 'fpr:::::::::" + nginxSigningFPR + ":\\n' ;;\n  *--dearmor*) cat ;;\n  *) exit 1 ;;\nesac\n"
	for name, body := range map[string]string{"curl": fakeCurl, "gpg": fakeGPG} {
		if err := os.WriteFile(filepath.Join(bin, name), []byte(body), 0755); err != nil {
			t.Fatal(err)
		}
	}
	key := filepath.Join(dir, "nginx.gpg")
	script := strings.ReplaceAll(nginxOrgKeyScript, nginxKeyring, key)
	cmd := exec.Command("sh", "-c", "umask 077\n"+script)
	cmd.Env = append(os.Environ(), "PATH="+bin+":"+os.Getenv("PATH"))
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("script: %v: %s", err, out)
	}
	fi, err := os.Stat(key)
	if err != nil {
		t.Fatal(err)
	}
	if fi.Mode().Perm() != 0644 {
		t.Fatalf("keyring permission = %04o, want 0644", fi.Mode().Perm())
	}
	data, err := os.ReadFile(key)
	if err != nil || string(data) != "test-public-key" {
		t.Fatalf("keyring: %q, %v", data, err)
	}
}
