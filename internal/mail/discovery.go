package mail

import (
	"encoding/json"
	"slices"

	"mpn/internal/site"
)

type discoveryService struct {
	Host     string `json:"host"`
	Port     int    `json:"port"`
	Security string `json:"security"`
}

type discoveryDocument struct {
	Version int               `json:"version"`
	Domains []string          `json:"domains"`
	IMAP    *discoveryService `json:"imap,omitempty"`
	SMTP    *discoveryService `json:"smtp,omitempty"`
}

// DiscoveryJSON emits only public connection settings. Requiring an exact
// intersection avoids advertising unrelated site aliases or mail-only domains.
func DiscoveryJSON(enabled bool, host string, domains []string, sites []site.Site) (string, error) {
	d := discoveryDocument{Version: 1, Domains: []string{}}
	if enabled {
		if err := ValidDomain(host); err != nil {
			return "", err
		}
		for _, s := range sites {
			if !s.TLS || !s.Webmail || s.CustomVhost != "" {
				continue
			}
			for _, name := range s.Hostnames {
				if ValidDomain(name) == nil && slices.Contains(domains, name) {
					d.Domains = append(d.Domains, name)
				}
			}
		}
		slices.Sort(d.Domains)
		d.Domains = slices.Compact(d.Domains)
		if len(d.Domains) > 0 {
			d.IMAP = &discoveryService{Host: host, Port: 993, Security: "tls"}
			d.SMTP = &discoveryService{Host: host, Port: 587, Security: "starttls"}
		}
	}
	b, err := json.Marshal(d)
	if err != nil {
		return "", err
	}
	return string(b) + "\n", nil
}
