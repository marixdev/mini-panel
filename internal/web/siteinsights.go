package web

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"mpn/internal/site"
	"mpn/internal/webauth"
)

type siteInsights struct {
	Mobile bool
	Score  float64
	LCP    string
	CLS    string
	TBT    string
}

const insightEndpoint = "https://www.googleapis.com/pagespeedonline/v5/runPagespeed"

var insightAPIKey = regexp.MustCompile(`^[A-Za-z0-9_-]{20,128}$`)

type insightFailure string

func (f insightFailure) Error() string { return string(f) }

func (s *Server) insightKeyPath() string {
	if s.Sessions.File == "" {
		return ""
	}
	return filepath.Join(filepath.Dir(s.Sessions.File), "pagespeed-api-key")
}

func (s *Server) pageSpeedInsights(w http.ResponseWriter, r *http.Request, ss webauth.Session) {
	T := translatorForWriter(w)
	row, status, msg := s.findSiteText(T, r.PathValue("name"))
	if status != 0 {
		http.Error(w, msg, status)
		return
	}
	if !site.ValidDomain(row.Primary()) {
		http.NotFound(w, r)
		return
	}
	v := view{Page: "site", Tab: "insights", Site: row}
	w.Header().Set("Cache-Control", "no-store")
	path := s.insightKeyPath()
	key := strings.TrimSpace(os.Getenv("MPN_PAGESPEED_API_KEY"))
	if key == "" && path != "" {
		if data, err := os.ReadFile(path); err == nil {
			key = strings.TrimSpace(string(data))
		}
		v.InsightKeyEditable = true
		v.InsightKeySet = key != ""
	}
	if r.Method == http.MethodPost && r.PostFormValue("action") == "save-key" {
		if !s.isAdmin(ss) || !v.InsightKeyEditable {
			http.Error(w, http.StatusText(http.StatusForbidden), http.StatusForbidden)
			return
		}
		value := strings.TrimSpace(r.PostFormValue("api-key"))
		if !insightAPIKey.MatchString(value) || webauth.WriteOwned(path, []byte(value), -1, -1) != nil {
			v.Error = T("site.insights.key.error")
			s.show(w, http.StatusBadRequest, ss, v)
			return
		}
		http.Redirect(w, r, "/sites/"+row.Name+"/insights", http.StatusSeeOther)
		return
	}
	if r.Method == http.MethodPost {
		strategy := "mobile"
		if r.PostFormValue("strategy") == "desktop" {
			strategy = "desktop"
		}
		if s.insightRuns.Add(1) > 2 {
			s.insightRuns.Add(-1)
			http.Error(w, T("site.insights.error"), http.StatusTooManyRequests)
			return
		}
		defer s.insightRuns.Add(-1)
		result, err := measureSite(r.Context(), row.URL(), strategy, key)
		if err != nil {
			var failure insightFailure
			if errors.As(err, &failure) {
				v.Error = T(string(failure))
			} else {
				v.Error = T("site.insights.error")
			}
		} else {
			v.Insights = &result
		}
	}
	s.show(w, http.StatusOK, ss, v)
}

func measureSite(ctx context.Context, target, strategy, key string) (siteInsights, error) {
	params := url.Values{"url": {target}, "strategy": {strategy}, "category": {"performance"}}
	if key != "" {
		params.Set("key", key)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet,
		insightEndpoint+"?"+params.Encode(), nil)
	if err != nil {
		return siteInsights{}, err
	}
	client := http.Client{Timeout: 90 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse
	}}
	resp, err := client.Do(req)
	if err != nil {
		return siteInsights{}, err
	}
	defer resp.Body.Close()
	return parseSiteInsights(resp.StatusCode, resp.Body, strategy)
}

func parseSiteInsights(status int, body io.Reader, strategy string) (siteInsights, error) {
	if status == http.StatusTooManyRequests {
		return siteInsights{}, insightFailure("site.insights.quota")
	}
	var report struct {
		Error struct {
			Status  string
			Errors  []struct{ Reason string }
			Details []struct{ Reason string }
		}
		Lighthouse struct {
			RuntimeError struct{ Code string }
			Categories   map[string]struct{ Score *float64 }
			Audits       map[string]struct{ DisplayValue string }
		} `json:"lighthouseResult"`
	}
	if err := json.NewDecoder(io.LimitReader(body, 16<<20)).Decode(&report); err != nil {
		return siteInsights{}, err
	}
	if report.Error.Status == "RESOURCE_EXHAUSTED" {
		return siteInsights{}, insightFailure("site.insights.quota")
	}
	for _, item := range append(report.Error.Errors, report.Error.Details...) {
		switch item.Reason {
		case "rateLimitExceeded", "dailyLimitExceeded", "quotaExceeded", "userRateLimitExceeded":
			return siteInsights{}, insightFailure("site.insights.quota")
		case "keyInvalid", "accessNotConfigured", "ipRefererBlocked", "API_KEY_INVALID", "SERVICE_DISABLED", "API_KEY_SERVICE_BLOCKED", "API_KEY_IP_ADDRESS_BLOCKED", "API_KEY_HTTP_REFERRER_BLOCKED":
			return siteInsights{}, insightFailure("site.insights.key.error")
		}
	}
	if status == http.StatusUnauthorized || status == http.StatusForbidden {
		return siteInsights{}, insightFailure("site.insights.key.error")
	}
	if status != http.StatusOK {
		return siteInsights{}, errors.New("PageSpeed Insights request failed")
	}
	if report.Lighthouse.RuntimeError.Code != "" {
		return siteInsights{}, insightFailure("site.insights.audit.error")
	}
	score := report.Lighthouse.Categories["performance"].Score
	if score == nil {
		return siteInsights{}, errors.New("PageSpeed Insights returned no performance score")
	}
	points := *score * 100
	audits := report.Lighthouse.Audits
	return siteInsights{Mobile: strategy == "mobile", Score: points,
		LCP: audits["largest-contentful-paint"].DisplayValue,
		CLS: audits["cumulative-layout-shift"].DisplayValue,
		TBT: audits["total-blocking-time"].DisplayValue}, nil
}
