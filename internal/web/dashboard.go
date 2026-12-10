package web

import (
	"net/http"

	"mpn/internal/webauth"
)

func (s *Server) dashboardPage(w http.ResponseWriter, r *http.Request, ss webauth.Session) {
	T := translatorForWriter(w)
	v := s.siteList(T, ss)
	v.Page = "dashboard"
	v.Mon = s.monitorView(T, r)
	v.Audit = s.recentActivity(w)
	s.show(w, http.StatusOK, ss, v)
}
