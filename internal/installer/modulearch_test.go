package installer

import (
	"strings"
	"testing"

	"mpn/internal/osinfo"
)

func TestModuleFileNamesTheCPU(t *testing.T) {
	if got := ModuleFile(ModPageSpeed, "trixie", "amd64"); got != "ngx_pagespeed_module-trixie-nginx1.30.9.so" {
		t.Errorf("amd64 keeps the old name, got %s", got)
	}
	if got := ModuleFile(ModModSecurity, "noble", "arm64"); got != "ngx_http_modsecurity_module-noble-nginx1.30.9-arm64.so" {
		t.Errorf("arm64 adds -arm64, got %s", got)
	}
}

// Every system that takes nginx from nginx.org has a pinned module for both CPUs.
func TestModuleSumsCoverBothCPUs(t *testing.T) {
	for kind, sums := range moduleSums {
		for _, c := range []string{"jammy", "noble", "resolute", "bookworm", "trixie", "el9", "el10"} {
			for _, k := range []string{moduleKey(c, "amd64"), moduleKey(c, "arm64")} {
				s := sums[k]
				if len(s) != 64 || strings.Trim(s, "0123456789abcdef") != "" {
					t.Errorf("%s %s: %q is not a SHA-256", kind, k, s)
				}
			}
		}
	}
}

// The one candidate release must be used for both glibc modules, even on EL.
// Old nginx.org binaries must not load modules built for a newer ABI.
func TestNginxCandidateWAFModuleSelection(t *testing.T) {
	if AlpineNginxCandidate != NginxVersion {
		t.Fatal("Alpine and glibc candidate versions differ")
	}
	for _, target := range osinfo.Supported() {
		for _, module := range []string{ModPageSpeed, ModModSecurity} {
			url, sum, err := moduleSource(target, module)
			if err != nil || !strings.Contains(url, "/"+modulesRelease+"/") || !strings.Contains(url, "-nginx"+NginxVersion) || len(sum) != 64 {
				t.Fatalf("%s %s: candidate module source %q %q %v", target.Codename, module, url, sum, err)
			}
		}
		if _, err := WAFPackagesPlan(target, "nginx version: nginx/1.30.7"); err == nil {
			t.Fatalf("%s accepted an incompatible nginx.org version", target.Codename)
		}
		if _, err := WAFPackagesPlan(target, "nginx version: nginx/"+NginxVersion); err != nil {
			t.Fatalf("%s rejected the pinned ABI: %v", target.Codename, err)
		}
	}
}
