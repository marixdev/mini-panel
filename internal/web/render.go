package web

import (
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"html/template"
	"io"
	"log"
	"net/http"
	"strings"
	"sync"

	"mpn/internal/svcport"
)

//go:embed templates/*.html
var templateFS embed.FS

//go:embed assets/brand/*.svg assets/brand/fail2ban.png assets/404-server.webp assets/logo.svg assets/app.css assets/panel.css assets/app.js assets/theme.js assets/terminal.js assets/fileeditor.js assets/filemanager.js assets/monitor.js assets/editor assets/fonts assets/vendor/xterm.js assets/vendor/xterm.css assets/vendor/addon-fit.js assets/sqliteadmin/manager.css assets/sqliteadmin/manager.js
var assetFS embed.FS

// page is a page drawn from the files in templates/: a shell (the frame around the page) and the page's own content.
type page struct {
	load  func() *template.Template
	shell string
}

// Register page loaders without parsing HTML. The same binary also runs the root helper
// and short-lived CLI commands, which must not allocate the web templates at startup.
var pages = func() map[string]page {
	m := map[string]page{}
	for name, shell := range map[string]string{"login": "auth", "setup": "auth", "notfound": "auth", "sites": "base", "result": "base", "confirm": "base", "action2fa": "base", "sitenew": "base", "site": "base", "fileedit": "base", "filerename": "base", "pmaopen": "base", "firewall": "base", "security": "base", "email": "base", "cloudlist": "base", "monitor": "base", "dashboard": "base", "services": "base", "cloudflare-dns": "base", "local-dns": "base", "pagespeed": "base", "activation": "base", "support": "base", "settings": "base", "users": "base", "update": "base", "emailcf": "base", "activity": "base", "notify": "base", "dbremote": "base", "sqlitebrowse": "base", "sqlitemanager": "base", "dbsettings": "base"} {
		m[name] = page{shell: shell, load: sync.OnceValue(func() *template.Template {
			return template.Must(template.New(name).Funcs(template.FuncMap{"T": T, "stamp": stampText, "asset": assetURL, "serviceBrand": serviceBrand, "join": strings.Join, "ports": svcport.Join, "dnsRecordTypes": func() []string { return []string{"A", "AAAA", "CNAME", "MX", "TXT", "NS", "SRV"} }, "portServices": func() []string { return svcport.Services }, "siteMenu": siteMenu, "dict": dict, "lang": func() string { return defaultLanguage }, "langInfo": func() language { return languageOf(defaultLanguage) }, "languages": func() []language { return languages }, "runtime": func(row siteRow) string { return row.Runtime() }}).
				ParseFS(templateFS, append([]string{"templates/" + shell + ".html", "templates/" + name + ".html", "templates/language.html", "templates/footer.html", "templates/meter.html"}, extraTemplates[name]...)...))
		})}
	}
	return m
}()

func (s *Server) execute(w io.Writer, v view) {
	v.Resource = s.Resource
	v.CommunityEnabled = s.Activation != nil
	setIonCubeNotices(&v)
	T := translatorForWriter(w)
	if p, ok := pages[v.Page]; ok {
		v.Title = T("page." + v.Page)
		v.Nav = navOf[v.Page]
		v.Foot = s.footer()
		// The status and the first part of the page are already sent when a template fails, so the person sees a page cut
		// short. The reason goes to the log instead of being thrown away.
		localized, err := p.load().Clone()
		if err != nil {
			log.Printf("clone page %s: %v", v.Page, err)
			return
		}
		localized.Funcs(template.FuncMap{"siteMenu": func(row siteRow) []siteTabGroup { return resourceSiteMenu(s.Resource, row) }, "T": T, "lang": func() string { return writerLanguage(w) }, "langInfo": func() language { return languageOf(writerLanguage(w)) }, "runtime": func(row siteRow) string { return row.RuntimeText(T) }})
		if err := localized.ExecuteTemplate(w, shellName[p.shell], v); err != nil {
			log.Printf("page %s could not be drawn completely: %v", v.Page, err)
		}
		return
	}
	_, _ = io.WriteString(w, "unknown page")
}

// assetFiles maps the name a page uses to the embedded file and its type.
var assetFiles = map[string]struct{ path, ctype string }{
	"sqliteadmin/manager.css": {"assets/sqliteadmin/manager.css", "text/css; charset=utf-8"},
	"sqliteadmin/manager.js":  {"assets/sqliteadmin/manager.js", "text/javascript; charset=utf-8"},
	"brand/adminer.svg":       {"assets/brand/adminer.svg", "image/svg+xml"},
	"brand/almalinux.svg":     {"assets/brand/almalinux.svg", "image/svg+xml"},
	"brand/apache.svg":        {"assets/brand/apache.svg", "image/svg+xml"},
	"brand/centos.svg":        {"assets/brand/centos.svg", "image/svg+xml"},
	"brand/debian.svg":        {"assets/brand/debian.svg", "image/svg+xml"},
	"brand/dovecot.svg":       {"assets/brand/dovecot.svg", "image/svg+xml"},
	"brand/fail2ban.png":      {"assets/brand/fail2ban.png", "image/png"},
	"brand/memcached.svg":     {"assets/brand/memcached.svg", "image/svg+xml"},
	"brand/mariadb.svg":       {"assets/brand/mariadb.svg", "image/svg+xml"},
	"brand/mysql.svg":         {"assets/brand/mysql.svg", "image/svg+xml"},
	"brand/nginx.svg":         {"assets/brand/nginx.svg", "image/svg+xml"},
	"brand/nodejs.svg":        {"assets/brand/nodejs.svg", "image/svg+xml"},
	"brand/php.svg":           {"assets/brand/php.svg", "image/svg+xml"},
	"brand/phpmyadmin.svg":    {"assets/brand/phpmyadmin.svg", "image/svg+xml"},
	"brand/postfix.svg":       {"assets/brand/postfix.svg", "image/svg+xml"},
	"brand/postgresql.svg":    {"assets/brand/postgresql.svg", "image/svg+xml"},
	"brand/redis.svg":         {"assets/brand/redis.svg", "image/svg+xml"},
	"brand/rocky-linux.svg":   {"assets/brand/rocky-linux.svg", "image/svg+xml"},
	"brand/telegram.svg":      {"assets/brand/telegram.svg", "image/svg+xml"},
	"brand/ubuntu.svg":        {"assets/brand/ubuntu.svg", "image/svg+xml"},
	"404-server.webp":         {"assets/404-server.webp", "image/webp"},
	"logo.svg":                {"assets/logo.svg", "image/svg+xml"},
	"app.css":                 {"assets/app.css", "text/css; charset=utf-8"},
	"panel.css":               {"assets/panel.css", "text/css; charset=utf-8"},
	// JetBrains Mono, the one typeface of the interface, as a variable font in three subsets. The browser fetches only
	// the subsets a page actually needs, and the Vietnamese one carries the letters with diacritics.
	"jbmono-latin.woff2":     {"assets/fonts/jbmono-latin.woff2", "font/woff2"},
	"jbmono-latin-ext.woff2": {"assets/fonts/jbmono-latin-ext.woff2", "font/woff2"},
	"jbmono-vi.woff2":        {"assets/fonts/jbmono-vi.woff2", "font/woff2"},
	"app.js":                 {"assets/app.js", "text/javascript; charset=utf-8"},
	"theme.js":               {"assets/theme.js", "text/javascript; charset=utf-8"},
	"terminal.js":            {"assets/terminal.js", "text/javascript; charset=utf-8"},
	"fileeditor.js":          {"assets/fileeditor.js", "text/javascript; charset=utf-8"},
	"filemanager.js":         {"assets/filemanager.js", "text/javascript; charset=utf-8"},
	"monitor.js":             {"assets/monitor.js", "text/javascript; charset=utf-8"},
	"xterm.js":               {"assets/vendor/xterm.js", "text/javascript; charset=utf-8"},
	"xterm.css":              {"assets/vendor/xterm.css", "text/css; charset=utf-8"},
	"addon-fit.js":           {"assets/vendor/addon-fit.js", "text/javascript; charset=utf-8"},
}

// assetVersion is a short hash of each static file's content. It goes into the file's URL, so a browser that holds an
// older copy asks for the new one as soon as the file changes, instead of running a stale script for an hour.
var assetVersions = func() map[string]func() string {
	m := map[string]func() string{}
	for name, f := range assetFiles {
		m[name] = sync.OnceValue(func() string {
			r, err := assetFS.Open(f.path)
			if err != nil {
				panic(err) // the files are embedded
			}
			defer r.Close()
			h := sha256.New()
			if _, err := io.Copy(h, r); err != nil {
				panic(err)
			}
			return hex.EncodeToString(h.Sum(nil)[:4])
		})
	}
	return m
}()

func assetVersion(name string) string {
	if load := assetVersions[name]; load != nil {
		return load()
	}
	return ""
}

func assetURL(name string) string { return "/static/" + name + "?v=" + assetVersion(name) }

func (s *Server) assetRoutes(mux routeMux) {
	for name, f := range assetFiles {
		mux.HandleFunc("GET /static/"+name, func(w http.ResponseWriter, r *http.Request) {
			version := assetVersion(name)
			etag := `"` + version + `"`
			h := w.Header()
			h.Set("Content-Type", f.ctype)
			h.Set("ETag", etag)
			if r.URL.Query().Get("v") == version {
				h.Set("Cache-Control", "public, max-age=31536000, immutable") // same content
			} else {
				h.Set("Cache-Control", "no-cache")
			}
			if r.Header.Get("If-None-Match") == etag {
				w.WriteHeader(http.StatusNotModified)
				return
			}
			body, err := assetFS.Open(f.path)
			if err != nil {
				http.Error(w, "asset unavailable", http.StatusInternalServerError)
				return
			}
			defer body.Close()
			// Stream from the embedded filesystem; do not copy every asset into
			// a long-lived []byte when registering the web routes.
			_, _ = io.Copy(w, body)
		})
	}
}

// extraTemplates are files parsed together with a page, for parts of it that are too long to keep in one file.
var extraTemplates = map[string][]string{"site": {"templates/files.html", "templates/filedialogs.html", "templates/fileicons.html", "templates/overview.html", "templates/siteheader.html", "templates/ssl.html", "templates/vhost.html", "templates/cron.html", "templates/bgtab.html", "templates/deployment.html", "templates/logs.html", "templates/cloud.html", "templates/wordpress.html", "templates/siteemail.html", "templates/activityrows.html"}, "fileedit": {"templates/fileicons.html"}, "activity": {"templates/activityrows.html"}}
