package web

import (
	"net/http"
	"time"

	"mpn/internal/ctl"
	"mpn/internal/malware"
	"mpn/internal/site"
	"mpn/internal/webauth"
)

// scanView is the malware scan part of the security page; the first fields are the answer of "mpn scan status".
type scanView struct {
	Installed bool       `json:"installed"`
	On        bool       `json:"on"`
	Sites     []scanSite `json:"sites"`
	Error     string     `json:"-"`
	Total     int        `json:"-"`
}

type scanSite struct {
	Site     string            `json:"site"`
	Scanned  int64             `json:"scanned"`
	Files    int               `json:"files"`
	Findings []malware.Finding `json:"findings"`
	When     string            `json:"-"`
}

func (s *Server) scanPages(mux routeMux) {
	mux.HandleFunc("POST /security/scan/on", s.auth(s.scanOn))
	mux.HandleFunc("POST /security/scan/run", s.auth(s.scanRun))
	mux.HandleFunc("POST /security/scan/ignore", s.auth(s.scanIgnore))
}

// loadScan asks for the state of the scan. A failure is shown in the section and does not hide the rest of the page.
func (s *Server) loadScan(T translator) *scanView {
	v := &scanView{}
	v.Error = s.listText(T, ctl.Request{Op: "scan.status"}, v)
	for i := range v.Sites {
		x := &v.Sites[i]
		if x.Scanned > 0 {
			x.When = time.Unix(x.Scanned, 0).Local().Format("02/01/2006 15:04")
		}
		v.Total += len(x.Findings)
	}
	return v
}

func (s *Server) scanAction(w http.ResponseWriter, r *http.Request, title string, req ctl.Request) {
	T := translatorForWriter(w)
	res := s.runText(r, T, T(title), req)
	res.Back = "/security"
	s.finish(w, r, res)
}

func (s *Server) scanOn(w http.ResponseWriter, r *http.Request, ss webauth.Session) {
	if r.PostFormValue("on") == "1" {
		s.scanAction(w, r, "act.scan.on", ctl.Request{Op: "scan.enable"})
		return
	}
	s.scanAction(w, r, "act.scan.off", ctl.Request{Op: "scan.disable"})
}

func (s *Server) scanRun(w http.ResponseWriter, r *http.Request, ss webauth.Session) {
	T := translatorForWriter(w)
	name := r.PostFormValue("site")
	if name == "" {
		s.scanAction(w, r, "act.scan.run", ctl.Request{Op: "scan.run", All: true})
		return
	}
	if !site.ValidName(name) {
		s.refuseTo(w, ss, "/security", T("sec.fail"), T("scan.err.site"))
		return
	}
	s.scanAction(w, r, "act.scan.run", ctl.Request{Op: "scan.run", Site: name})
}

func (s *Server) scanIgnore(w http.ResponseWriter, r *http.Request, ss webauth.Session) {
	T := translatorForWriter(w)
	name, file := r.PostFormValue("site"), r.PostFormValue("file")
	if !site.ValidName(name) || malware.ValidRel(file) != nil {
		s.refuseTo(w, ss, "/security", T("sec.fail"), T("scan.err.file"))
		return
	}
	s.scanAction(w, r, "act.scan.ignore", ctl.Request{Op: "scan.ignore", Site: name, ScanFile: file})
}
