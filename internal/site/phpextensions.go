package site

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
)

// ValidPHPExtension restricts all profile settings to fixed optional IDs.
// It does not imply that the installed PHP binary can toggle that module.
func ValidPHPExtension(id string) bool {
	switch id {
	case "bcmath", "curl", "exif", "ftp", "gd", "intl", "soap", "sockets", "sqlite3", "pdo_sqlite", "zip", "ioncube", "redis", "memcached":
		return true
	}
	return false
}

func ValidatePHPExtensions(overrides map[string]bool) error {
	if len(overrides) > 14 {
		return fmt.Errorf("too many PHP extension overrides")
	}
	for id := range overrides {
		if !ValidPHPExtension(id) {
			return fmt.Errorf("unsupported PHP extension ID %q", id)
		}
	}
	return nil
}

// PHPProfileName is deterministic for a site, version and desired extension
// settings. A changed profile gets a different service and socket, so nginx
// can switch only once the new FPM master is ready.
func (s Site) PHPProfileName() string {
	if len(s.PHPExtensions) == 0 {
		return ""
	}
	raw, _ := json.Marshal(s.PHPExtensions) // sorted map keys
	sum := sha256.Sum256(append([]byte(s.Name+"\x00"+s.PHPVersion+"\x00"), raw...))
	return "mpn-php-site-" + s.Name + "-" + hex.EncodeToString(sum[:10])
}

func (s Site) PHPProfileDir() string    { return "/etc/mpn/php-profiles/" + s.PHPProfileName() }
func (s Site) PHPProfileSocket() string { return "/run/mpn-php-sites/" + s.PHPProfileName() + ".sock" }

// NginxPHPSocket is the Debian/Ubuntu/EL socket chosen by the generated
// vhost. The experimental Alpine layout uses its own socket helper.
func (s Site) NginxPHPSocket() string {
	if name := s.PHPProfileName(); name != "" {
		return "/run/php/" + name + ".sock"
	}
	return "/run/php/" + s.Name + ".sock"
}
