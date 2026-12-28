package web

import (
    "path"
    "strings"
    "mpn/internal/resourceprofile"
)

func resourcePath(m resourceprofile.Mode, url string) bool {
    if !m.Limited() { return true }
    p := strings.Split(strings.Trim(path.Clean(url), "/"), "/")
    switch p[0] {
    case "email", "notify", "_notify", "databases", "_pma", "_adminer", "pma", "adminer", "backups", "pagespeed":
        return false
    case "dns":
        return len(p) < 2 || p[1] != "local"
    case "users":
        return len(p) < 2 || p[1] != "pma"
    case "security":
        if len(p) > 1 {
            switch p[1] { case "waf", "f2b", "unban", "scan", "cloudflare": return false }
        }
    case "services":
        return len(p) < 2 || m.Service(p[1])
    case "sites":
        if len(p) > 2 {
            switch p[2] {
            case "databases", "backups", "cloud", "app", "wordpress", "wp", "cache", "speed", "webmail", "email", "cron", "background", "pm2", "deploy", "insights": return false
            }
        }
    }
    return true
}

func resourceSiteMenu(m resourceprofile.Mode, row siteRow) []siteTabGroup {
    var groups []siteTabGroup
    for _, group := range siteMenu(row) {
        var tabs []siteTabLink
        for _, tab := range group.Tabs {
            if resourcePath(m, "/sites/"+row.Name+tab.Path) { tabs=append(tabs,tab) }
        }
        if len(tabs)>0 { groups=append(groups,siteTabGroup{group.Key,tabs}) }
    }
    return groups
}
