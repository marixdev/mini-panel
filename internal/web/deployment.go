package web

import (
	"net/http"
	"net/url"
	"strconv"

	"mpn/internal/ctl"
	"mpn/internal/pm2"
	"mpn/internal/webauth"
)

type pm2View struct {
	Bin, Home, Error string
	Processes        []pm2.Process
}

type deployView struct {
	Enabled                bool
	URL, Current, Previous string
}

func (s *Server) loadPM2(T translator, r *http.Request, row siteRow) *pm2View {
	v := &pm2View{Bin: r.URL.Query().Get("bin"), Home: r.URL.Query().Get("home")}
	if v.Bin != "" {
		v.Error = s.listText(T, ctl.Request{Op: "site.pm2list", Site: row.Name, PM2Bin: v.Bin, PM2Home: v.Home}, &v.Processes)
	}
	return v
}

func (s *Server) pm2Action(w http.ResponseWriter, r *http.Request, ss webauth.Session) {
	name := r.PathValue("name")
	T := translatorForWriter(w)
	id, err := strconv.Atoi(r.PostFormValue("id"))
	if err != nil || id < 0 {
		http.Error(w, "Invalid PM2 process ID", 400)
		return
	}
	req := ctl.Request{Op: "site.pm2action", Site: name, PM2Bin: r.PostFormValue("bin"), PM2Home: r.PostFormValue("home"), PM2ID: id, PM2Action: r.PostFormValue("action")}
	res := s.runText(r, T, "PM2", req)
	res.Back = siteTab(name, "pm2") + "?" + url.Values{"bin": {req.PM2Bin}, "home": {req.PM2Home}}.Encode()
	s.finish(w, r, res)
}

func (s *Server) deployAction(w http.ResponseWriter, r *http.Request, ss webauth.Session) {
	name := r.PathValue("name")
	T := translatorForWriter(w)
	op := map[string]string{"enable": "site.deploysetup", "rollback": "site.deployrollback"}[r.PostFormValue("action")]
	if op == "" {
		http.Error(w, "Invalid deployment action", 400)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	res := s.runText(r, T, T("tab.deploy"), ctl.Request{Op: op, Site: name})
	res.Back = siteTab(name, "deploy")
	s.finish(w, r, res)
}
