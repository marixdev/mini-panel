package web

import "testing"

func TestToolTranslations(t *testing.T) {
	keys := []string{
		"page.pagespeed",
		"site.dns.guide", "site.dns.guide.create", "site.dns.guide.permissions",
		"site.dns.guide.scope", "site.dns.guide.save",
		"site.insights.choose", "site.insights.locked", "site.insights.guide",
		"site.insights.guide.enable", "site.insights.guide.create", "site.insights.guide.restrict", "site.insights.guide.save",
		"site.speed.intro", "site.speed.run", "site.speed.device", "site.speed.running",
		"site.speed.server", "site.speed.total", "site.speed.bytes", "site.speed.probe.error",
		"site.speed.regions", "site.speed.location", "site.speed.regions.error",
		"site.speed.accessibility", "site.speed.practices", "site.speed.opportunities",
		"site.speed.savings", "site.speed.export", "site.speed.export.html",
		"site.insights.key", "site.dns.token", "site.insights.credentials", "site.speed.index",
	}
	for _, lang := range languages {
		for _, key := range keys {
			if catalogs[lang.Code][key] == "" {
				t.Errorf("%s is missing %s", lang.Code, key)
			}
		}
		if lang.Code != "en" {
			for _, key := range []string{"site.speed.intro", "site.dns.guide.scope", "site.insights.guide.enable"} {
				if catalogs[lang.Code][key] == en[key] {
					t.Errorf("%s still shows English for %s", lang.Code, key)
				}
			}
		}
	}
}
