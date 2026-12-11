package web

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"golang.org/x/net/publicsuffix"

	"mpn/internal/site"
	"mpn/internal/webauth"
)

type domainRegistration struct {
	Domain      string   `json:"domain"`
	Registrar   string   `json:"registrar"`
	Created     string   `json:"created"`
	Expires     string   `json:"expires"`
	Updated     string   `json:"updated"`
	Status      []string `json:"status"`
	Nameservers []string `json:"nameservers"`
}

var rdapBootstrap struct {
	sync.Mutex
	expires  time.Time
	services map[string]string
}

var rdapClient = &http.Client{Timeout: 7 * time.Second, CheckRedirect: func(req *http.Request, via []*http.Request) error {
	if len(via) >= 4 || req.URL.Scheme != "https" || req.URL.Host != via[0].URL.Host || req.URL.User != nil {
		return http.ErrUseLastResponse
	}
	return nil
}}

func getRDAP(ctx context.Context, endpoint string, result any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "application/rdap+json, application/json")
	resp, err := rdapClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return errors.New("registry lookup failed")
	}
	return json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(result)
}

func registryRDAP(ctx context.Context, tld string) (string, error) {
	rdapBootstrap.Lock()
	defer rdapBootstrap.Unlock()
	if time.Now().After(rdapBootstrap.expires) {
		var response struct{ Services [][2][]string }
		if err := getRDAP(ctx, "https://data.iana.org/rdap/dns.json", &response); err != nil {
			return "", err
		}
		services := make(map[string]string)
		for _, group := range response.Services {
			for _, raw := range group[1] {
				u, err := url.Parse(raw)
				if err != nil || u.Scheme != "https" || u.Hostname() == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" {
					continue
				}
				for _, suffix := range group[0] {
					services[suffix] = strings.TrimRight(u.String(), "/")
				}
				break
			}
		}
		rdapBootstrap.services = services
		rdapBootstrap.expires = time.Now().Add(24 * time.Hour)
	}
	if endpoint := rdapBootstrap.services[tld]; endpoint != "" {
		return endpoint, nil
	}
	return "", errors.New("no RDAP registry for domain")
}

func (s *Server) websiteWhois(w http.ResponseWriter, r *http.Request, _ webauth.Session) {
	T := translatorForWriter(w)
	row, status, msg := s.findSiteText(T, r.PathValue("name"))
	if status != 0 {
		http.Error(w, msg, status)
		return
	}
	host := strings.ToLower(strings.TrimSuffix(row.Primary(), "."))
	domain, err := publicsuffix.EffectiveTLDPlusOne(host)
	if err != nil || !site.ValidDomain(host) {
		http.Error(w, T("site.whois.error"), http.StatusBadRequest)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 14*time.Second)
	defer cancel()
	tld := domain[strings.LastIndexByte(domain, '.')+1:]
	endpoint, err := registryRDAP(ctx, tld)
	if err == nil {
		var details domainRegistration
		details, err = lookupRegistration(ctx, endpoint, domain)
		if err == nil {
			w.Header().Set("Cache-Control", "no-store")
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(details)
			return
		}
	}
	http.Error(w, T("site.whois.error"), http.StatusBadGateway)
}

func lookupRegistration(ctx context.Context, endpoint, domain string) (domainRegistration, error) {
	var report struct {
		LDHName     string
		Status      []string
		Events      []struct{ EventAction, EventDate string }
		Nameservers []struct{ LDHName string }
		Entities    []struct {
			Roles      []string
			VCardArray []json.RawMessage
		}
	}
	if err := getRDAP(ctx, endpoint+"/domain/"+url.PathEscape(domain), &report); err != nil {
		return domainRegistration{}, err
	}
	if !strings.EqualFold(strings.TrimSuffix(report.LDHName, "."), domain) {
		return domainRegistration{}, errors.New("invalid RDAP domain response")
	}
	result := domainRegistration{Domain: domain, Status: report.Status}
	for _, event := range report.Events {
		switch event.EventAction {
		case "registration":
			result.Created = event.EventDate
		case "expiration":
			result.Expires = event.EventDate
		case "last changed":
			result.Updated = event.EventDate
		}
	}
	for _, ns := range report.Nameservers {
		if ns.LDHName != "" {
			result.Nameservers = append(result.Nameservers, ns.LDHName)
		}
	}
	for _, entity := range report.Entities {
		for _, role := range entity.Roles {
			if role == "registrar" && len(entity.VCardArray) == 2 {
				var properties [][]json.RawMessage
				if json.Unmarshal(entity.VCardArray[1], &properties) == nil {
					for _, property := range properties {
						if len(property) >= 4 && string(property[0]) == `"fn"` {
							_ = json.Unmarshal(property[3], &result.Registrar)
							break
						}
					}
				}
			}
		}
	}
	return result, nil
}
