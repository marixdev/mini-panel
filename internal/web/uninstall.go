package web

import (
	"net/http"
	"os"

	"mpn/internal/ctl"
	"mpn/internal/webauth"
)

// The removal of the whole panel from the machine, from the Update page. The person picks one of two modes, back every website up
// first or delete everything, and types the name of the machine. The helper starts "mpn uninstall" in the background, which checks
// the name again; the panel stops answering soon after.

func (s *Server) uninstallRoutes(mux routeMux) {
	mux.HandleFunc("GET /uninstall", s.auth(s.uninstallPage))
	mux.HandleFunc("POST /uninstall", s.auth(s.uninstallStart))
}

func machineName() string {
	h, _ := os.Hostname()
	return h
}

func (s *Server) uninstallPage(w http.ResponseWriter, r *http.Request, ss webauth.Session) {
	T := translatorForWriter(w)
	s.show(w, http.StatusOK, ss, view{Page: "confirm", Confirm: &confirm{
		Title: T("un.title"), Warning: T("un.warn"), Action: "/uninstall", Expect: machineName(), Button: T("un.btn"), Back: "/update",
		Radios: []check{
			{Name: "mode", Value: "backup", Label: T("un.mode.backup"), On: true},
			{Name: "mode", Value: "all", Label: T("un.mode.all")},
		}}})
}

func (s *Server) uninstallStart(w http.ResponseWriter, r *http.Request, ss webauth.Session) {
	T := translatorForWriter(w)
	mode, name := r.PostFormValue("mode"), machineName()
	switch {
	case mode != "backup" && mode != "all":
		s.refuseTo(w, ss, "/uninstall", T("un.fail"), T("un.err.mode"))
	case name == "" || r.PostFormValue("confirm") != name:
		s.refuseTo(w, ss, "/uninstall", T("un.fail"), T("err.confirm"))
	default:
		res := s.runText(r, T, T("un.started"), ctl.Request{Op: "panel.uninstall", UninstallMode: mode, Hostname: name})
		res.Back = "/update"
		s.finish(w, r, res)
	}
}
