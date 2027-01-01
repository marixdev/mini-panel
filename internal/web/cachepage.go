package web

import (
	"net/http"
	"strconv"
	"time"

	"mpn/internal/ctl"
	"mpn/internal/services"
	"mpn/internal/webauth"
)

// The cache card of a website's Overview: its own Redis and Memcached, each on a socket only the website's account can open.

// cacheRow is one line of `mpn site cache -name X -json`.
type cacheRow struct {
	Kind      string `json:"kind"`
	Backend   string `json:"backend,omitempty"`
	Installed bool   `json:"installed"`
	On        bool   `json:"on"`
	MemoryMB  int    `json:"memory_mb"`
	DefaultMB int    `json:"default_mb"`
	State     string `json:"state"`
	Socket    string `json:"socket"`
}

// Label is the name of the program.
func (c cacheRow) Label() string {
	if c.Kind == "redis" {
		if c.Backend == "Valkey" {
			return "Redis (Valkey)"
		}
		return "Redis"
	}
	return "Memcached"
}

// Memory is the amount shown in the form: the one in use, or the default for a cache that is off.
func (c cacheRow) Memory() int {
	if c.MemoryMB > 0 {
		return c.MemoryMB
	}
	if c.DefaultMB > 0 {
		return c.DefaultMB
	}
	return 64
}

func (s *Server) cacheRoutes(mux routeMux) {
	mux.HandleFunc("POST /sites/{name}/cache", s.auth(s.saveCache))
}

func (s *Server) loadCaches(T translator, siteName string) ([]cacheRow, string) {
	var rows []cacheRow
	if e := s.listText(T, ctl.Request{Op: "site.cacheinfo", Site: siteName}, &rows); e != "" {
		return nil, e
	}
	return rows, ""
}

func (s *Server) saveCache(w http.ResponseWriter, r *http.Request, ss webauth.Session) {
	T := translatorForWriter(w)
	row, status, msg := s.findSiteText(T, r.PathValue("name"))
	if status != 0 {
		http.Error(w, msg, status)
		return
	}
	kind := r.PostFormValue("kind")
	back := siteTab(row.Name, "")
	if kind != services.Redis && kind != services.Memcached {
		s.refuseTo(w, ss, back, T("err.nothing"), T("cache.err.kind"))
		return
	}
	on := r.PostFormValue("on") == "1"
	mb, _ := strconv.Atoi(r.PostFormValue("memory"))
	if on && (mb < 16 || mb > 2048) {
		s.refuseTo(w, ss, back, T("err.nothing"), T("cache.err.memory"))
		return
	}
	title := T("act.cache.on", kind, row.Name)
	if !on {
		title = T("act.cache.off", kind, row.Name)
	}
	res := s.runText(r, T, title, ctl.Request{Op: "site.cache", Site: row.Name, CacheKind: kind, CacheMB: mb, Enable: on})
	res.Back = back
	s.finish(w, r, res)
}

// postgresOn says whether this machine runs PostgreSQL. The Services list says; the answer is kept for a minute, since the Databases
// tab asks on every visit.
func (s *Server) postgresOn() bool {
	if v, ok := s.pgSeen.Load().(pgSeen); ok && time.Since(v.at) < time.Minute {
		return v.on
	}
	var items []services.Item
	on := false
	if s.listText(T, ctl.Request{Op: "services.status"}, &items) == "" {
		for _, it := range items {
			if it.Key == services.Postgres && it.Installed {
				on = true
			}
		}
	}
	s.pgSeen.Store(pgSeen{on: on, at: time.Now()})
	return on
}

type pgSeen struct {
	on bool
	at time.Time
}
