// Package localdns models zones served by Mini Panel's authoritative BIND instance.
package localdns

import (
	"fmt"
	"net/netip"
	"regexp"
	"strconv"
	"strings"
	"time"
)

type Record struct {
	Name, Type, Value string
	TTL               uint32
}

type Zone struct {
	Name, NS, SecondaryNS, Primary, Secondary string
	Serial                                    uint32
	Records                                   []Record
}

type Change struct {
	Action string
	Zone   Zone
	Record Record
	Index  int
	Serial uint32
}

type State struct {
	Enabled, Running bool
	Zones            []Zone
	Agents           []string           `json:",omitempty"`
	Catalogs         map[string]Catalog `json:",omitempty"`
}

var domainLabel = regexp.MustCompile(`^[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?$`)
var ownerLabel = regexp.MustCompile(`^[_a-z0-9](?:[_a-z0-9-]{0,61}[_a-z0-9])?$`)

func validName(s string, owner bool) bool {
	if len(s) > 253 || s == "" {
		return false
	}
	for i, label := range strings.Split(s, ".") {
		if owner && (ownerLabel.MatchString(label) || i == 0 && label == "*") {
			continue
		}
		if !domainLabel.MatchString(label) {
			return false
		}
	}
	return true
}

func fqdn(s string) string { return strings.TrimSuffix(strings.ToLower(s), ".") + "." }

func validAddress(s string) bool {
	a, err := netip.ParseAddr(s)
	return err == nil && a.Zone() == "" && !a.IsUnspecified() && !a.IsMulticast()
}

// ValidZoneName accepts a canonical ASCII DNS zone name.
func ValidZoneName(name string) bool {
	return validName(name, false) && strings.Contains(name, ".")
}

func (z Zone) Validate() error {
	if !ValidZoneName(z.Name) {
		return fmt.Errorf("invalid zone name")
	}
	if z.Primary != "" {
		if !validAddress(z.Primary) || z.NS != "" || z.SecondaryNS != "" || z.Secondary != "" || len(z.Records) != 0 {
			return fmt.Errorf("invalid secondary zone configuration")
		}
		return nil
	}
	if !validName(strings.TrimSuffix(fqdn(z.NS), "."), false) ||
		(z.SecondaryNS != "" && (!validName(strings.TrimSuffix(fqdn(z.SecondaryNS), "."), false) || fqdn(z.SecondaryNS) == fqdn(z.NS))) ||
		(z.Secondary != "" && !validAddress(z.Secondary)) {
		return fmt.Errorf("invalid nameserver or transfer address")
	}
	for _, r := range z.Records {
		if _, err := r.line(z.Name); err != nil {
			return err
		}
	}
	return nil
}

func (r Record) line(zone string) (string, error) {
	name := strings.ToLower(strings.TrimSpace(r.Name))
	if strings.HasSuffix(name, ".") {
		name = strings.TrimSuffix(name, ".")
		switch {
		case name == zone:
			name = "@"
		case strings.HasSuffix(name, "."+zone):
			name = strings.TrimSuffix(name, "."+zone)
		default:
			return "", fmt.Errorf("owner is outside the zone")
		}
	}
	if name != "@" && !validName(name, true) {
		return "", fmt.Errorf("invalid record name")
	}
	value := strings.TrimSpace(r.Value)
	kind := strings.ToUpper(r.Type)
	switch kind {
	case "A", "AAAA":
		addr, err := netip.ParseAddr(value)
		if err != nil || addr.Zone() != "" || (kind == "A" && !addr.Is4()) || (kind == "AAAA" && (!addr.Is6() || addr.Is4In6())) {
			return "", fmt.Errorf("invalid %s address", kind)
		}
		value = addr.String()
	case "CNAME", "NS":
		if kind == "CNAME" && name == "@" || !validName(strings.TrimSuffix(fqdn(value), "."), false) {
			return "", fmt.Errorf("invalid %s record", kind)
		}
		value = fqdn(value)
	case "MX", "SRV":
		parts := strings.Fields(value)
		count := 2
		if kind == "SRV" {
			count = 4
		}
		if len(parts) != count || !validName(strings.TrimSuffix(fqdn(parts[count-1]), "."), false) {
			return "", fmt.Errorf("invalid %s value", kind)
		}
		for i := range parts[:count-1] {
			n, err := strconv.ParseUint(parts[i], 10, 16)
			if err != nil {
				return "", fmt.Errorf("invalid %s numeric field", kind)
			}
			parts[i] = strconv.FormatUint(n, 10)
		}
		parts[count-1] = fqdn(parts[count-1])
		value = strings.Join(parts, " ")
	case "TXT":
		if len(value) > 255 {
			return "", fmt.Errorf("TXT value is longer than 255 bytes")
		}
		var b strings.Builder
		b.WriteByte('"')
		for i := 0; i < len(value); i++ {
			fmt.Fprintf(&b, "\\%03d", value[i])
		}
		b.WriteByte('"')
		value = b.String()
	default:
		return "", fmt.Errorf("unsupported record type")
	}
	if r.TTL > 2147483647 {
		return "", fmt.Errorf("invalid TTL")
	}
	return fmt.Sprintf("%s %d IN %s %s\n", name, r.TTL, kind, value), nil
}

func (z Zone) Text() (string, error) {
	if err := z.Validate(); err != nil {
		return "", err
	}
	if z.Primary != "" {
		return "", fmt.Errorf("secondary zones are loaded from the primary")
	}
	var b strings.Builder
	fmt.Fprintf(&b, "$TTL 3600\n@ IN SOA %s hostmaster.%s. (%d 3600 900 1209600 300)\n@ IN NS %s\n", fqdn(z.NS), z.Name, z.Serial, fqdn(z.NS))
	if z.SecondaryNS != "" {
		fmt.Fprintf(&b, "@ IN NS %s\n", fqdn(z.SecondaryNS))
	}
	for _, r := range z.Records {
		line, _ := r.line(z.Name)
		b.WriteString(line)
	}
	return b.String(), nil
}

func (s *State) Change(c Change) error {
	name := strings.TrimSuffix(strings.ToLower(strings.TrimSpace(c.Zone.Name)), ".")
	for i, z := range s.Zones {
		if z.Name != name {
			continue
		}
		if c.Action == "create" {
			return fmt.Errorf("zone already exists")
		}
		if z.Serial != c.Serial {
			return fmt.Errorf("zone changed, reload it and try again")
		}
		switch c.Action {
		case "delete-zone":
			s.Zones = append(s.Zones[:i], s.Zones[i+1:]...)
			return nil
		case "settings":
			if z.Primary == "" {
				z.NS, z.SecondaryNS, z.Secondary = c.Zone.NS, c.Zone.SecondaryNS, c.Zone.Secondary
			} else {
				if c.Zone.Primary == "" {
					return fmt.Errorf("primary server IP is required")
				}
				z.Primary = c.Zone.Primary
			}
		case "add", "edit", "delete":
			if z.Primary != "" {
				return fmt.Errorf("manage records on the primary DNS server")
			}
			if c.Action != "add" && (c.Index < 0 || c.Index >= len(z.Records)) {
				return fmt.Errorf("record no longer exists")
			}
			switch c.Action {
			case "add":
				if len(z.Records) >= 500 {
					return fmt.Errorf("zone has reached its record limit")
				}
				z.Records = append(z.Records, c.Record)
			case "edit":
				z.Records[c.Index] = c.Record
			case "delete":
				z.Records = append(z.Records[:c.Index], z.Records[c.Index+1:]...)
			}
		default:
			return fmt.Errorf("unknown zone action")
		}
		z.Serial++
		if err := z.Validate(); err != nil {
			return err
		}
		s.Zones[i] = z
		return nil
	}
	if c.Action != "create" {
		return fmt.Errorf("zone not found")
	}
	if len(s.Zones) >= 50 {
		return fmt.Errorf("zone limit reached")
	}
	z := c.Zone
	z.Name, z.Serial = name, uint32(time.Now().Unix())
	if err := z.Validate(); err != nil {
		return err
	}
	s.Zones = append(s.Zones, z)
	return nil
}
