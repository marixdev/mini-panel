package installer

import (
	"strings"
	"testing"

	"mpn/internal/tune"
)

const alpineRelease = "ID=alpine\nVERSION_ID=\"3.25.1\"\n"

func TestAlpineBasePlan(t *testing.T) {
	p, err := BuildAlpineBase(alpineRelease, "8.4", "mariadb", tune.New(tune.Input{RAMMB: 512, CPUs: 1}))
	if err != nil {
		t.Fatal(err)
	}
	for _, step := range p {
		for _, a := range step.Actions {
			if a.Path == "/etc/my.cnf.d/zz-mpn.cnf" {
				if !strings.Contains(a.Content, "innodb_buffer_pool_size = 32M") || !strings.Contains(a.Content, "aria_pagecache_buffer_size=16M") || !strings.Contains(a.Content, "max_connections = 20") {
					t.Fatalf("missing low-memory MariaDB config: %s", a.Content)
				}
				if !strings.Contains(a.Content, "bind-address = 127.0.0.1") || !strings.Contains(a.Content, "skip-networking=0") {
					t.Fatalf("MariaDB must accept TCP on loopback only: %s", a.Content)
				}
			}
		}
	}
	s := p.String()
	for _, want := range []string{"apk add --no-cache", "nginx=" + alpineNginxAPKVersion, "nginx-openrc=" + alpineNginxAPKVersion, "nginx/" + AlpineNginxCandidate, "php84-fpm", "php84-sqlite3", "php84-pdo_sqlite", "mariadb-openrc", "worker_processes 1", "worker_connections 1024", "rc-service nginx start", "rc-service php-fpm84 start", "rc-service mariadb start", "/etc/my.cnf.d/zz-mpn.cnf"} {
		if !strings.Contains(s, want) {
			t.Errorf("missing %q", want)
		}
	}
	for _, bad := range []string{"systemctl", "apt-get", "dnf", "rc-service nftables start"} {
		if strings.Contains(s, bad) {
			t.Errorf("unexpected %q", bad)
		}
	}
}

func TestAlpineBaseRejectsUnsupported(t *testing.T) {
	profile := tune.New(tune.Input{RAMMB: 512, CPUs: 1})
	for _, c := range []struct{ release, php, engine string }{
		{"ID=debian\nVERSION_ID=13", "8.4", "mariadb"},
		{"ID=alpine\nVERSION_ID=3.24", "8.4", "mariadb"},
		{alpineRelease, "7.5", "mariadb"},
		{alpineRelease, "8.4", "mysql"},
	} {
		if _, err := BuildAlpineBase(c.release, c.php, c.engine, profile); err == nil {
			t.Errorf("expected rejection for %+v", c)
		}
	}
	p, err := BuildAlpineBase(alpineRelease, "none", "none", profile)
	if err != nil || len(p) != 2 {
		t.Fatalf("minimal web stack: %v %v", p, err)
	}
}

func TestAlpineBaseLegacyPHP(t *testing.T) {
	profile := tune.New(tune.Input{RAMMB: 512, CPUs: 1})
	for _, version := range []string{"5.6", "7.0", "7.1", "7.2", "7.3", "7.4", "8.0", "8.1", "8.2"} {
		t.Run(version, func(t *testing.T) {
			p, err := BuildAlpineBase(alpineRelease, version, "none", profile)
			if err != nil {
				t.Fatal(err)
			}
			// Plan.String intentionally abbreviates long shell arguments.
			// Verify the actual executor inputs, including the pinned URL.
			var body strings.Builder
			for _, step := range p {
				for _, action := range step.Actions {
					body.WriteString(action.Path + "\n" + strings.Join(action.Args, " ") + "\n")
				}
			}
			s := body.String()
			service := "mpn-php" + strings.ReplaceAll(version, ".", "") + "-fpm"
			for _, want := range []string{alpinePHPSourceRelease, "/etc/init.d/" + service, "/opt/mpn/php/" + version + "/etc/conf.d/99-mpn-opcache.ini"} {
				if !strings.Contains(s, want) {
					t.Errorf("missing %q", want)
				}
			}
			for _, bad := range []string{"rc-service " + service + " start", "rc-update add " + service, "php" + strings.ReplaceAll(version, ".", "") + "-fpm="} {
				if strings.Contains(s, bad) {
					t.Errorf("unexpected eager or native installation: %q", bad)
				}
			}
		})
	}
}
