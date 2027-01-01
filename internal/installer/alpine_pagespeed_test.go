package installer

import (
	"strings"
	"testing"
)

func TestAlpinePageSpeedStagePlan(t *testing.T) {
	for _, arch := range []string{"amd64", "arm64"} {
		p, err := AlpinePageSpeedStagePlan(arch)
		if err != nil {
			t.Fatal(err)
		}
		var args []string
		for _, step := range p {
			for _, action := range step.Actions {
				args = append(args, action.Args...)
			}
		}
		s := strings.Join(args, "\n")
		for _, want := range []string{"alpine-pagespeed-1.30.9-rc1", "nginx=1.30.9-r0", "sha256sum", AlpinePageSpeedModule, "libstdc++"} {
			if !strings.Contains(s, want) {
				t.Fatalf("%s missing %s", arch, want)
			}
		}
		if strings.Contains(s, "gcompat") || strings.Contains(s, "glibc") {
			t.Fatal("non-native dependency")
		}
	}
	if _, err := AlpinePageSpeedStagePlan("386"); err == nil {
		t.Fatal("unexpected arch")
	}
}
