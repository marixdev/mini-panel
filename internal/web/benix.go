package web

import (
	"crypto/rand"
	"net/http"
	"slices"
	"strings"
	"sync"
	"time"

	"mpn/internal/benix"
	"mpn/internal/ctl"
	"mpn/internal/webauth"
)

type benixResult struct {
	ID      string
	Report  benix.Report
	Raw     string
	Expires time.Time
	URL     string
	Busy    bool
}

type benixResults struct {
	mu      sync.Mutex
	pending map[string]benixResult
}

func (b *benixResults) result(session string) (benixResult, bool) {
	b.mu.Lock()
	defer b.mu.Unlock()
	r, ok := b.pending[session]
	return r, ok && time.Now().Before(r.Expires)
}

func (b *benixResults) remember(session string, result benixResult) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.pending == nil {
		b.pending = make(map[string]benixResult)
	}
	now := time.Now()
	for key, r := range b.pending {
		if !now.Before(r.Expires) {
			delete(b.pending, key)
		}
	}
	if len(b.pending) >= 32 {
		oldest := session
		for key, r := range b.pending {
			if current, ok := b.pending[oldest]; !ok || r.Expires.Before(current.Expires) {
				oldest = key
			}
		}
		delete(b.pending, oldest)
	}
	b.pending[session] = result
}

func (b *benixResults) beginPublish(session, id string) (benixResult, bool) {
	b.mu.Lock()
	defer b.mu.Unlock()
	r, ok := b.pending[session]
	if !ok || r.ID != id || r.Busy || r.URL != "" || !time.Now().Before(r.Expires) {
		return benixResult{}, false
	}
	r.Busy = true
	b.pending[session] = r
	return r, true
}

func (b *benixResults) endPublish(session, id, url string) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if r, ok := b.pending[session]; ok && r.ID == id {
		r.URL, r.Busy = url, false
		b.pending[session] = r
	}
}

func (s *Server) benixPage(w http.ResponseWriter, r *http.Request, ss webauth.Session) {
	T := translatorForWriter(w)
	var sites []siteRow
	err := s.listText(T, ctl.Request{Op: "site.list"}, &sites)
	sites = slices.DeleteFunc(sites, func(row siteRow) bool {
		return row.Kind != "go" || row.App != "benix"
	})
	v := view{Page: "benix", Sites: sites, Error: err, BenixVersion: benix.Version}
	if result, ok := s.benixResults.result(ss.CSRF); ok {
		v.BenixResult = &result
		v.BenixTargets = slices.DeleteFunc(slices.Clone(sites), func(row siteRow) bool { return !row.TLS })
	}
	w.Header().Set("Cache-Control", "no-store")
	s.show(w, http.StatusOK, ss, v)
}

func (s *Server) benixRun(w http.ResponseWriter, r *http.Request, ss webauth.Session) {
	T := translatorForWriter(w)
	answer, err := s.askText(T, ctl.Request{Op: "benix.run", Actor: s.clientAddr(r)})
	if err != nil {
		s.refuseTo(w, ss, "/benix", T("benix.run"), T("err.helper", err.Error()))
		return
	}
	if !answer.OK {
		s.refuseTo(w, ss, "/benix", T("benix.run"), plainErrorText(T, answer.Error))
		return
	}
	report, err := benix.Parse([]byte(answer.Output))
	if err != nil {
		s.refuseTo(w, ss, "/benix", T("benix.run"), err.Error())
		return
	}
	s.benixResults.remember(ss.CSRF, benixResult{
		ID: rand.Text(), Raw: answer.Output, Report: report, Expires: time.Now().Add(30 * time.Minute),
	})
	http.Redirect(w, r, "/benix#benchmark", http.StatusSeeOther)
}

func (s *Server) benixPublish(w http.ResponseWriter, r *http.Request, ss webauth.Session) {
	T := translatorForWriter(w)
	result, ok := s.benixResults.beginPublish(ss.CSRF, r.PostFormValue("result"))
	if !ok {
		s.refuseTo(w, ss, "/benix", T("benix.publish"), T("benix.expired"))
		return
	}
	res := s.runText(r, T, T("benix.publish"), ctl.Request{
		Op: "benix.publish", Site: r.PostFormValue("site"), BenixReport: result.Raw,
	})
	url := ""
	if res.OK {
		url = strings.TrimSpace(res.Output)
	}
	s.benixResults.endPublish(ss.CSRF, result.ID, url)
	if !res.OK {
		res.Back = "/benix"
		s.finish(w, r, res)
		return
	}
	http.Redirect(w, r, "/benix#benchmark", http.StatusSeeOther)
}
