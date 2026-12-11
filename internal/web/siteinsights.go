package web

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"os"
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
		result, err := measureSite(r.Context(), row.URL(), strategy)
		if err != nil {
			v.Error = T("site.insights.error")
		} else {
			v.Insights = &result
		}
	}
	w.Header().Set("Cache-Control", "no-store")
	s.show(w, http.StatusOK, ss, v)
}

func measureSite(ctx context.Context, target, strategy string) (siteInsights, error) {
	params := url.Values{"url": {target}, "strategy": {strategy}, "category": {"performance"}}
	if key := os.Getenv("MPN_PAGESPEED_API_KEY"); key != "" {
		params.Set("key", key)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet,
		"https://pagespeedonline.googleapis.com/pagespeedonline/v5/runPagespeed?"+params.Encode(), nil)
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
	if resp.StatusCode != http.StatusOK {
		return siteInsights{}, errors.New("PageSpeed Insights failed")
	}
	var report struct {
		Lighthouse struct {
			Categories map[string]struct{ Score *float64 }
			Audits     map[string]struct{ DisplayValue string }
		} `json:"lighthouseResult"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 16<<20)).Decode(&report); err != nil {
		return siteInsights{}, err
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
