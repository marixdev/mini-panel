package domainreg

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"math"
	"net/http"
	"net/url"
	"strings"
	"sync"

	"golang.org/x/sync/singleflight"
	"time"

	"golang.org/x/net/publicsuffix"

	"mpn/internal/site"
)

type Registration struct {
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

// WarningDays is the website warning window and the first Telegram reminder.
const WarningDays = 30

func Domain(host string) (string, error) {
	host = strings.ToLower(strings.TrimSuffix(host, "."))
	if !site.ValidDomain(host) {
		return "", errors.New("invalid hostname")
	}
	for candidate := host; candidate != ""; {
		suffix, icann := publicsuffix.PublicSuffix(candidate)
		if icann {
			prefix, ok := strings.CutSuffix(host, "."+suffix)
			if ok {
				return prefix[strings.LastIndexByte(prefix, '.')+1:] + "." + suffix, nil
			}
			break
		}
		_, candidate, _ = strings.Cut(candidate, ".")
	}
	return "", errors.New("no public domain")
}

func DaysRemaining(now, expiration time.Time) int {
	if !expiration.After(now) {
		return 0
	}
	return int(math.Ceil(expiration.Sub(now).Hours() / 24))
}

var cache = struct {
	sync.Mutex
	results map[string]cacheEntry
}{results: make(map[string]cacheEntry)}

type cacheEntry struct {
	record Registration
	err    error
	until  time.Time
}

var lookups singleflight.Group

func Lookup(ctx context.Context, host string) (Registration, error) {
	domain, err := Domain(host)
	if err != nil {
		return Registration{}, err
	}
	result := lookups.DoChan(domain, func() (any, error) {
		cache.Lock()
		entry, ok := cache.results[domain]
		cache.Unlock()
		if ok && time.Now().Before(entry.until) {
			return entry.record, entry.err
		}
		lookupCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 14*time.Second)
		defer cancel()
		endpoint, err := registryRDAP(lookupCtx, domain[strings.LastIndexByte(domain, '.')+1:])
		var record Registration
		if err == nil {
			record, err = lookupRegistration(lookupCtx, endpoint, domain)
		}
		ttl := 6 * time.Hour
		if err != nil {
			ttl = 5 * time.Minute
		}
		cache.Lock()
		if len(cache.results) >= 2048 {
			for key, old := range cache.results {
				if time.Now().After(old.until) {
					delete(cache.results, key)
				}
			}
		}
		if len(cache.results) < 2048 {
			cache.results[domain] = cacheEntry{record, err, time.Now().Add(ttl)}
		}
		cache.Unlock()
		return record, err
	})
	select {
	case <-ctx.Done():
		return Registration{}, ctx.Err()
	case reply := <-result:
		if reply.Err != nil {
			return Registration{}, reply.Err
		}
		return reply.Val.(Registration), nil
	}
}

func lookupRegistration(ctx context.Context, endpoint, domain string) (Registration, error) {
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
		return Registration{}, err
	}
	if !strings.EqualFold(strings.TrimSuffix(report.LDHName, "."), domain) {
		return Registration{}, errors.New("invalid RDAP domain response")
	}
	result := Registration{Domain: domain, Status: report.Status}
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
