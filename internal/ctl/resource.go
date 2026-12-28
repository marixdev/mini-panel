package ctl

import (
    "strings"
    "mpn/internal/resourceprofile"
)

// ResourceAllowed is enforced before the privileged helper executes a request.
func ResourceAllowed(m resourceprofile.Mode, r Request) bool {
    if !m.Limited() { return true }
    switch r.Op {
    case "services.install", "services.control", "services.remove":
        return m.Service(r.SvcKey)
    case "site.add", "site.kind", "site.set":
        return m.Kind(r.Kind) && r.PHPBackend != "apache"
    }
    for _, prefix := range []string{"db.", "mail.", "scan.", "notify.", "localdns.", "backup.", "cloud.", "app.", "wp.", "site.cache", "site.speed", "site.webmail", "site.bg", "site.cron", "site.pm2", "site.deploy", "security.waf", "security.f2b", "security.unban", "security.cloudflare"} {
        if strings.HasPrefix(r.Op, prefix) { return false }
    }
    return true
}
