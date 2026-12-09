package web

import (
	"net/http"
	"time"

	"mpn/internal/audit"
	"mpn/internal/ctl"
	"mpn/internal/webauth"
)

func (s *Server) dashboardPage(w http.ResponseWriter, r *http.Request, ss webauth.Session) {
	T := translatorForWriter(w)
	v := s.siteList(T, ss)
	v.Page = "dashboard"
	v.Mon = s.monitorView(T, r)
	v.Audit = &auditView{}
	var recent audit.Page
	v.Audit.Error = s.listText(T, ctl.Request{Op: "audit.list", Limit: 6}, &recent)
	if v.Audit.Error == "" {
		for _, entry := range recent.Entries {
			v.Audit.Rows = append(v.Audit.Rows, auditRow{
				Entry:  entry,
				When:   time.Unix(entry.At, 0).Format("02/01 15:04"),
				Action: audit.OpName(writerLanguage(w), entry.Op),
			})
		}
	}
	s.show(w, http.StatusOK, ss, v)
}
