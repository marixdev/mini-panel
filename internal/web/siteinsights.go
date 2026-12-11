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
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"mpn/internal/ctl"
	"mpn/internal/site"
	"mpn/internal/webauth"
)

type siteInsights struct {
	Mobile                            bool
	Score                             float64
	LCP                               string
	CLS                               string
	TBT                               string
	Accessibility, BestPractices, SEO string
	INP, FCP, SpeedIndex              string
	Opportunities                     []speedOpportunity
}

type speedOpportunity struct {
	Name, Value string
	Savings     float64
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

type insightTarget struct {
	ID, Domain, URL string
}

func (s *Server) insightPages(mux routeMux) {
	mux.HandleFunc("GET /pagespeed", s.auth(s.pageSpeedInsights))
	mux.HandleFunc("POST /pagespeed", s.auth(s.pageSpeedInsights))
	mux.HandleFunc("GET /sites/{name}/insights", s.auth(func(w http.ResponseWriter, r *http.Request, _ webauth.Session) {
		http.Redirect(w, r, "/pagespeed?site="+url.QueryEscape(r.PathValue("name")), http.StatusSeeOther)
	}))
	mux.HandleFunc("POST /sites/{name}/insights", s.auth(s.pageSpeedInsights))
}

func (s *Server) pageSpeedInsights(w http.ResponseWriter, r *http.Request, ss webauth.Session) {
	T := translatorForWriter(w)
	v := view{Page: "pagespeed"}
	w.Header().Set("Cache-Control", "no-store")
	path := s.insightKeyPath()
	key := strings.TrimSpace(os.Getenv("MPN_PAGESPEED_API_KEY"))
	if key == "" && path != "" {
		if data, err := os.ReadFile(path); err == nil {
			key = strings.TrimSpace(string(data))
		}
		v.InsightKeyEditable = true
	}
	v.InsightKeySet = key != ""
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
		http.Redirect(w, r, "/pagespeed", http.StatusSeeOther)
		return
	}

	var rows []siteRow
	if msg := s.listText(T, ctl.Request{Op: "site.list"}, &rows); msg != "" {
		http.Error(w, msg, http.StatusBadGateway)
		return
	}
	selected, legacy := r.URL.Query().Get("target"), r.URL.Query().Get("site")
	if r.Method == http.MethodPost {
		selected, legacy = r.PostFormValue("target"), r.PathValue("name")
	}
	admin := s.isAdmin(ss)
	var delegated webauth.User
	if !admin {
		delegated, _ = s.delegatedUser(ss.User)
	}
	for _, row := range rows {
		if !admin && !delegated.RoleOn(row.Name).AtLeast(webauth.RoleView) {
			continue
		}
		scheme := "http"
		if row.TLS {
			scheme = "https"
		}
		for _, domain := range row.Hostnames {
			if !site.ValidDomain(domain) {
				continue
			}
			target := insightTarget{ID: row.Name + "|" + domain, Domain: domain, URL: scheme + "://" + domain + "/"}
			v.InsightTargets = append(v.InsightTargets, target)
			v.SpeedCanRun = v.SpeedCanRun || admin || delegated.RoleOn(row.Name).AtLeast(webauth.RoleManage)
			if selected == target.ID || (selected == "" && legacy == row.Name && domain == row.Primary()) {
				v.Site, v.InsightTarget = row, target
			}
		}
	}
	if r.Method == http.MethodPost {
		if v.InsightTarget.ID == "" || !s.canFunc(ss, v.Site.Name)("manage") {
			http.Error(w, http.StatusText(http.StatusForbidden), http.StatusForbidden)
			return
		}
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
		v.SpeedRan = true
		v.SpeedMobile = strategy == "mobile"
		v.SpeedGoogle = r.PostFormValue("google") == "yes" && key != ""
		v.SpeedGlobal = r.PostFormValue("global") == "yes"
		var probe speedProbe
		var report siteInsights
		var probeErr, regionErr, insightErr error
		var regions []speedRegion
		var checks sync.WaitGroup
		checks.Go(func() { probe, probeErr = probeWebsite(r.Context(), v.InsightTarget.URL) })
		if v.SpeedGoogle {
			checks.Go(func() { report, insightErr = measureSite(r.Context(), v.InsightTarget.URL, strategy, key) })
		}
		if v.SpeedGlobal {
			checks.Go(func() { regions, regionErr = checkHostRegions(r.Context(), v.InsightTarget.URL) })
		}
		checks.Wait()
		if probeErr == nil {
			v.SpeedProbe = &probe
		}
		v.SpeedRegions = regions
		v.SpeedRegionError = regionErr != nil
		if v.SpeedGoogle {
			if insightErr == nil {
				v.Insights = &report
			} else {
				var failure insightFailure
				if errors.As(insightErr, &failure) {
					v.Error = T(string(failure))
				} else {
					v.Error = T("site.insights.error")
				}
			}
		}
	}
	s.show(w, http.StatusOK, ss, v)
}

func measureSite(ctx context.Context, target, strategy, key string) (siteInsights, error) {
	params := url.Values{"url": {target}, "strategy": {strategy}, "category": {"performance", "accessibility", "best-practices", "seo"}}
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
			Audits       map[string]struct {
				Title, DisplayValue string
				Details             struct {
					Type             string
					OverallSavingsMs float64
				}
			}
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
	audits := report.Lighthouse.Audits
	result := siteInsights{Mobile: strategy == "mobile", Score: *score * 100,
		LCP:        audits["largest-contentful-paint"].DisplayValue,
		CLS:        audits["cumulative-layout-shift"].DisplayValue,
		TBT:        audits["total-blocking-time"].DisplayValue,
		FCP:        audits["first-contentful-paint"].DisplayValue,
		SpeedIndex: audits["speed-index"].DisplayValue,
		INP:        audits["interaction-to-next-paint"].DisplayValue,
	}
	scorePoints := func(name string) string {
		if score := report.Lighthouse.Categories[name].Score; score != nil {
			return strconv.FormatFloat(*score*100, 'f', 0, 64)
		}
		return ""
	}
	result.Accessibility, result.BestPractices, result.SEO = scorePoints("accessibility"), scorePoints("best-practices"), scorePoints("seo")
	for _, audit := range audits {
		if audit.Details.Type == "opportunity" && audit.Details.OverallSavingsMs > 0 {
			result.Opportunities = append(result.Opportunities, speedOpportunity{audit.Title, audit.DisplayValue, audit.Details.OverallSavingsMs})
		}
	}
	sort.Slice(result.Opportunities, func(i, j int) bool {
		a, b := result.Opportunities[i], result.Opportunities[j]
		if a.Savings == b.Savings {
			return a.Name < b.Name
		}
		return a.Savings > b.Savings
	})
	return result, nil
}
