package web

import (
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPageSpeedReportsQuotaAndKeyErrorsSeparately(t *testing.T) {
	for _, tc := range []struct {
		status int
		body   string
		want   insightFailure
	}{
		{429, "", "site.insights.quota"},
		{403, `{"error":{"errors":[{"reason":"dailyLimitExceeded"}]}}`, "site.insights.quota"},
		{400, `{"error":{"details":[{"reason":"API_KEY_INVALID"}]}}`, "site.insights.key.error"},
		{200, `{"lighthouseResult":{"runtimeError":{"code":"NO_FCP"}}}`, "site.insights.audit.error"},
	} {
		_, err := parseSiteInsights(tc.status, strings.NewReader(tc.body), "mobile")
		if err != tc.want {
			t.Errorf("HTTP %d: got %v, want %v", tc.status, err, tc.want)
		}
	}
	result, err := parseSiteInsights(200, strings.NewReader(`{"lighthouseResult":{"categories":{"performance":{"score":0.91}},"audits":{"largest-contentful-paint":{"displayValue":"1.2 s"}}}}`), "mobile")
	if err != nil || result.Score != 91 || result.LCP != "1.2 s" || !result.Mobile {
		t.Fatalf("report = %+v, %v", result, err)
	}
}

func TestPageSpeedKeyIsSharedAndStaysOnTheServer(t *testing.T) {
	t.Setenv("MPN_PAGESPEED_API_KEY", "")
	dir := t.TempDir()
	h, _, c, csrf := setupWith(t, sitePageAnswers(), func(s *Server) {
		s.Sessions.File = filepath.Join(dir, "sessions.json")
	})
	target := "/sites/blog/insights"
	const key = "AIza-example_test-only-key"
	w := do(h, "POST", target, url.Values{"csrf": {csrf}, "action": {"save-key"}, "api-key": {key}}, cookie(c))
	if w.Code != http.StatusSeeOther {
		t.Fatalf("save key: %d", w.Code)
	}
	data, err := os.ReadFile(filepath.Join(dir, "pagespeed-api-key"))
	if err != nil || string(data) != key {
		t.Fatalf("shared key was not stored: %v", err)
	}
	body := do(h, "GET", target, nil, cookie(c)).Body.String()
	if strings.Contains(body, key) || !strings.Contains(body, "https://pagespeed.web.dev/?url=") {
		t.Fatal("page exposed the key or omitted the fallback URL")
	}
}
