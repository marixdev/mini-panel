package localdns

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"net/netip"
	"strings"
)

// Catalog is private state. Its key is shared only with one DNS agent.
type Catalog struct {
	Name   string
	Secret string
	Serial uint32
}

// Enrollment is the only configuration handed to the DNS agent at join time.
type Enrollment struct {
	Catalog string
	Secret  string
	Primary string
}

func (e Enrollment) Validate() error {
	if !ValidZoneName(e.Catalog) || !strings.HasSuffix(e.Catalog, ".catalog.mpn.invalid") {
		return fmt.Errorf("invalid agent catalog")
	}
	if secret, err := base64.StdEncoding.Strict().DecodeString(e.Secret); err != nil || len(secret) != 32 ||
		base64.StdEncoding.EncodeToString(secret) != e.Secret {
		return fmt.Errorf("invalid catalog key")
	}
	if !validAddress(e.Primary) {
		return fmt.Errorf("invalid primary server IP")
	}
	return nil
}

func canonIP(s string) string {
	a, err := netip.ParseAddr(s)
	if err != nil {
		return ""
	}
	return a.Unmap().String()
}

func (s *State) EnrollAgent(address string) (Catalog, bool, error) {
	if !validAddress(address) {
		return Catalog{}, false, fmt.Errorf("invalid secondary server IP")
	}
	address = canonIP(address)
	if c, ok := s.Catalogs[address]; ok {
		return c, false, nil
	}
	if len(s.Catalogs) >= 25 {
		return Catalog{}, false, fmt.Errorf("agent limit reached")
	}
	if s.Catalogs == nil {
		s.Catalogs = make(map[string]Catalog)
	}
	var key [32]byte
	if _, err := rand.Read(key[:]); err != nil {
		return Catalog{}, false, err
	}
	digest := sha256.Sum256([]byte(address))
	c := Catalog{Name: fmt.Sprintf("%x.catalog.mpn.invalid", digest[:16]), Secret: base64.StdEncoding.EncodeToString(key[:])}
	s.Catalogs[address] = c
	return c, true, nil
}

func (s State) CatalogFor(z Zone) (Catalog, bool) {
	c, ok := s.Catalogs[canonIP(z.Secondary)]
	return c, ok
}

func (s State) CatalogText(address string, c Catalog) string {
	var text strings.Builder
	fmt.Fprintf(&text, "$TTL 60\n@ IN SOA . . (%d 60 30 86400 30)\n@ IN NS invalid.\nversion IN TXT \"1\"\n", c.Serial)
	for _, z := range s.Zones {
		if z.Primary == "" && canonIP(z.Secondary) == address {
			id := sha256.Sum256([]byte(z.Name))
			fmt.Fprintf(&text, "%x.zones IN PTR %s.\n", id[:16], z.Name)
		}
	}
	return text.String()
}

func (e Enrollment) Key() string {
	return fmt.Sprintf("key %q { algorithm hmac-sha256; secret %q; };\n", e.Catalog, e.Secret)
}

const AuthoritativeOptions = `
	recursion no;
	dnssec-validation no;
	allow-recursion { none; };
	allow-query-cache { none; };
	allow-transfer { none; };
	listen-on { any; };
	listen-on-v6 { any; };
	session-keyfile none;
`

// AgentConfig produces a secondary-only configuration. The catalog manages member additions and
// removals, and BIND persists transferred zones locally while the primary is unavailable.
func (e Enrollment) AgentConfig(cache, pidFile string) (string, error) {
	if err := e.Validate(); err != nil {
		return "", err
	}
	pid := "none"
	if pidFile != "" {
		pid = fmt.Sprintf("%q", pidFile)
	}
	return e.Key() + fmt.Sprintf(`options {
	directory %q;
	pid-file %s;
%s
	catalog-zones {
		zone %q default-masters { %s key %q; } zone-directory %q;
	};
};
controls {};
zone %q {
	type slave;
	masters { %s key %q; };
	file "mpn-dns-agent.catalog";
	allow-query { none; };
};
`, cache, pid, AuthoritativeOptions, e.Catalog, e.Primary, e.Catalog, cache, e.Catalog, e.Primary, e.Catalog), nil
}

// RevokeAgent removes the catalog and disables transfers to this address.
func (s *State) RevokeAgent(address string) bool {
	address = canonIP(address)
	if _, ok := s.Catalogs[address]; !ok {
		return false
	}
	delete(s.Catalogs, address)
	for i := range s.Zones {
		if canonIP(s.Zones[i].Secondary) == address {
			s.Zones[i].Secondary = ""
		}
	}
	return true
}
