package mail

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"mpn/internal/distro"
	"mpn/internal/executor"
)

func TestAlpineMailLabConfigure(t *testing.T) {
	if os.Getenv("MPN_ALPINE_MAIL_LAB") != "1" {
		t.Skip("isolated container only")
	}
	if distro.HostFamily() != distro.Alpine || os.Geteuid() != 0 {
		t.Fatal("requires Alpine root container")
	}
	s := goodState(t)
	s.Host = "mail.example.test"
	s.Domains = []string{"example.test"}
	s.Users[0].Address = "ten@example.test"
	key := s.Keys["example.com"]
	s.Keys = map[string]string{"example.test": key}
	s.Aliases = map[string][]string{"info@example.test": {"ten@example.test"}}
	pk, err := AlpineMailPackagesPlan(s.Host)
	if err != nil {
		t.Fatal(err)
	}
	if err = executor.Apply(pk, &executor.OS{Out: os.Stdout}, os.Stdout); err != nil {
		t.Fatal(err)
	}
	setup, err := AlpineMailSetupPlan(s)
	if err != nil {
		t.Fatal(err)
	}
	if err = executor.Apply(setup, &executor.OS{Out: os.Stdout}, os.Stdout); err != nil {
		t.Fatal(err)
	}
}

func TestAlpineMailLabStop(t *testing.T) {
	if os.Getenv("MPN_ALPINE_MAIL_LAB") != "1" {
		t.Skip("isolated container only")
	}
	if distro.HostFamily() != distro.Alpine || os.Geteuid() != 0 {
		t.Fatal("requires Alpine root container")
	}
	if err := executor.Apply(AlpineMailOffPlan(), &executor.OS{Out: os.Stdout}, os.Stdout); err != nil {
		t.Fatal(err)
	}
}

func TestAlpineMailLabRenewCertificate(t *testing.T) {
	if os.Getenv("MPN_ALPINE_MAIL_LAB") != "1" {
		t.Skip("isolated container only")
	}
	if distro.HostFamily() != distro.Alpine || os.Geteuid() != 0 {
		t.Fatal("requires Alpine root container")
	}
	dir := t.TempDir()
	cert, key := filepath.Join(dir, "cert.pem"), filepath.Join(dir, "key.pem")
	if out, err := exec.Command("openssl", "req", "-x509", "-newkey", "rsa:2048", "-nodes", "-days", "2", "-subj", "/CN=mail.example.test", "-addext", "subjectAltName=DNS:mail.example.test", "-keyout", key, "-out", cert).CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	chain, err := os.ReadFile(cert)
	if err != nil {
		t.Fatal(err)
	}
	priv, err := os.ReadFile(key)
	if err != nil {
		t.Fatal(err)
	}
	if err := executor.Apply(AlpineMailCertificatePlan(chain, priv), &executor.OS{Out: os.Stdout}, os.Stdout); err != nil {
		t.Fatal(err)
	}
}
