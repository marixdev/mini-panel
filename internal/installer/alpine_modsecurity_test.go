package installer

import (
	"strings"
	"testing"
)

func TestAlpineWAFDownloadPlan(t *testing.T) {
	for _, arch := range []string{"amd64", "arm64"} {
		p, digest, err := AlpineWAFDownloadPlan(arch, "/tmp/trusted")
		if err != nil || len(digest) != 64 {
			t.Fatalf("%s: %s %v", arch, digest, err)
		}
		var args []string
		for _, step := range p {
			for _, action := range step.Actions {
				args = append(args, action.Args...)
			}
		}
		out := strings.Join(args, "\n")
		for _, want := range []string{AlpineWAFBase, digest, AlpineWAFCRSSHA256, "nginx=1.30.9-r0", "sha256sum", "coreruleset-4.25.2.tar.gz"} {
			if !strings.Contains(out, want) {
				t.Errorf("%s missing %s", arch, want)
			}
		}
	}
	if _, _, err := AlpineWAFDownloadPlan("386", "/tmp/trusted"); err == nil {
		t.Fatal("unsupported architecture accepted")
	}
}
