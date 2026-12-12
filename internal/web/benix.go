package web

import (
	"net/http"
	"slices"

	"mpn/internal/ctl"
	"mpn/internal/provision"
	"mpn/internal/webauth"
)

func (s *Server) benixPage(w http.ResponseWriter, r *http.Request, ss webauth.Session) {
	var sites []siteRow
	err := s.listText(translatorForWriter(w), ctl.Request{Op: "site.list"}, &sites)
	sites = slices.DeleteFunc(sites, func(row siteRow) bool {
		return row.Kind != "go" || row.App != "benix"
	})
	s.show(w, http.StatusOK, ss, view{Page: "benix", Sites: sites, Error: err, BenixVersion: provision.BenixVersion})
}
