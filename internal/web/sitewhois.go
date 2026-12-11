package web

import (
	"encoding/json"
	"net/http"
	"time"

	"mpn/internal/domainreg"
	"mpn/internal/webauth"
)

func (s *Server) websiteWhois(w http.ResponseWriter, r *http.Request, _ webauth.Session) {
	T := translatorForWriter(w)
	row, status, msg := s.findSiteText(T, r.PathValue("name"))
	if status != 0 {
		http.Error(w, msg, status)
		return
	}
	details, err := domainreg.Lookup(r.Context(), row.Primary())
	if err != nil {
		http.Error(w, T("site.whois.error"), http.StatusBadGateway)
		return
	}
	result := struct {
		domainreg.Registration
		Days    *int `json:"days"`
		Expired bool `json:"expired"`
		Warning bool `json:"warning"`
	}{Registration: details}
	if expiration, err := time.Parse(time.RFC3339, details.Expires); err == nil {
		now := time.Now()
		days := domainreg.DaysRemaining(now, expiration)
		result.Days = &days
		result.Expired = !expiration.After(now)
		result.Warning = days <= domainreg.WarningDays
	}
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(result)
}
