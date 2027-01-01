package installer

import (
	"mpn/internal/site"
	"strings"
	"testing"
)

func TestAlpineCachePlans(t *testing.T) {
	s := site.Site{Name: "cachetest", User: "cachetest", Root: "/home/cachetest/htdocs", Kind: site.Static, Hostnames: []string{"cache.example.test"}}
	for _, kind := range []string{CacheRedis, CacheMemcached} {
		p, err := AlpineCacheOnPlan(kind, s, 32)
		if err != nil {
			t.Fatal(err)
		}
		contents := p.String()
		for _, step := range p {
			for _, a := range step.Actions {
				contents += "\n" + a.Content
			}
		}
		for _, want := range []string{"supervise-daemon", "--no-new-privs", "0700", CacheSocket(kind, s.Name), "rc-service " + AlpineCacheService(kind, s.Name) + " restart"} {
			if !strings.Contains(contents, want) {
				t.Errorf("%s missing %s", kind, want)
			}
		}
		if strings.Contains(contents, "systemctl") {
			t.Fatal("systemd leaked")
		}
		if _, err := AlpineCacheOnPlan(kind, s, 1); err == nil {
			t.Fatal("accepted invalid memory")
		}
		if _, err := AlpineCacheRemovePlan(kind, []string{s.Name}); err == nil {
			t.Fatal("removed in-use cache")
		}
		if _, err := AlpineCacheOffPlan(kind, "../bad"); err == nil {
			t.Fatal("accepted unsafe name")
		}
	}
}
