package distro

import (
	"fmt"
	"os"
	"regexp"
	"strings"
)

// DetectFamily is explicit platform detection for ported code. Unlike the legacy
// FromOSRelease function, it recognizes Alpine. Do not switch Current until the
// full installer, cleanup, firewall, and service lifecycles have been ported.
func DetectFamily(content string) Family {
	if releaseValue(content, "ID") == "alpine" {
		return Alpine
	}
	return FromOSRelease(content)
}

func releaseValue(content, key string) string {
	for _, line := range strings.Split(content, "\n") {
		k, v, ok := strings.Cut(strings.TrimSpace(line), "=")
		if ok && k == key {
			return strings.Trim(strings.TrimSpace(v), "\"'")
		}
	}
	return ""
}

// HostFamily is for commands that have explicitly been ported.
func HostFamily() Family {
	b, _ := os.ReadFile("/etc/os-release")
	return DetectFamily(string(b))
}

// ExperimentalAlpine reports whether this is the exact release used in CI.
func ExperimentalAlpine(content string) bool {
	v := releaseValue(content, "VERSION_ID")
	return DetectFamily(content) == Alpine && (v == "3.25" || strings.HasPrefix(v, "3.25."))
}

var serviceName = regexp.MustCompile("^[A-Za-z0-9][A-Za-z0-9_.@-]*$")
var openRCName = regexp.MustCompile("^[A-Za-z0-9][A-Za-z0-9_-]*$")

// AlpinePHPVersions includes pinned, parallel-installable musl builds and
// Alpine 3.25 native APKs. Keep the package paths separate.
func AlpinePHPVersions() []string {
	return []string{"5.6", "7.0", "7.1", "7.2", "7.3", "7.4", "8.0", "8.1", "8.2", "8.3", "8.4", "8.5"}
}

func AlpineNativePHPVersions() []string { return []string{"8.3", "8.4", "8.5"} }

func AlpineNativePHP(v string) bool {
	switch v {
	case "8.3", "8.4", "8.5":
		return true
	}
	return false
}

func AlpineSourcePHP(v string) bool {
	switch v {
	case "5.6", "7.0", "7.1", "7.2", "7.3", "7.4", "8.0", "8.1", "8.2":
		return true
	}
	return false
}

func AlpinePHP(v string) bool { return AlpineNativePHP(v) || AlpineSourcePHP(v) }

// ServiceCommand produces argument lists, never a shell command. OpenRC
// supports only service names, not systemd sockets/timers. Callers must also
// enforce their service and action allowlist (see services).
func (f Family) ServiceCommand(name, action string) ([]string, error) {
	if f == Alpine {
		if !openRCName.MatchString(name) {
			return nil, fmt.Errorf("invalid OpenRC service name %q", name)
		}
		switch action {
		case "enable":
			return []string{"rc-update", "add", name, "default"}, nil
		case "disable":
			return []string{"rc-update", "del", name, "default"}, nil
		case "start", "stop", "restart", "reload", "status", "checkconfig":
			return []string{"rc-service", name, action}, nil
		case "exists":
			return []string{"rc-service", "--exists", name}, nil
		}
	} else if f == Debian || f == EL {
		if !serviceName.MatchString(name) {
			return nil, fmt.Errorf("invalid systemd service name %q", name)
		}
		switch action {
		case "enable", "disable", "start", "stop", "restart", "reload", "status":
			return []string{"systemctl", action, name}, nil
		}
	}
	return nil, fmt.Errorf("unsupported service action %q for this platform", action)
}
