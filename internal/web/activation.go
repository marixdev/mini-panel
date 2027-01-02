package web

import (
	"errors"
	"net/http"

	"mpn/internal/community"
	"mpn/internal/webauth"
)

func (s *Server) activationPages(mux routeMux) {
	mux.HandleFunc("GET /activation", s.auth(s.showActivation))
	mux.HandleFunc("POST /activation/begin", s.auth(s.beginActivation))
	mux.HandleFunc("POST /activation/poll", s.auth(s.pollActivation))
}

func (s *Server) activationGate(w http.ResponseWriter, r *http.Request, ss webauth.Session) bool {
	if s.Activation == nil || !s.isAdmin(ss) {
		return true
	}
	switch r.Pattern {
	case "GET /activation", "POST /activation/begin", "POST /activation/poll", "POST /logout":
		return true
	}
	state, err := s.Activation.Status()
	if err == nil && state.Required && !state.Active {
		http.Redirect(w, r, "/activation", http.StatusSeeOther)
		return false
	}
	// A damaged local activation file must not lock a server out of its panel.
	return true
}

func (s *Server) activationView(w http.ResponseWriter, r *http.Request, ss webauth.Session, err error) {
	if s.Activation == nil {
		http.NotFound(w, r)
		return
	}
	T := translatorForWriter(w)
	v, readErr := s.Activation.Status()
	if readErr != nil {
		err = readErr
	}
	page := view{Page: "activation", Activation: &v}
	status := http.StatusOK
	if err != nil {
		status = http.StatusServiceUnavailable
		page.Error = T("activation.unavailable")
		if errors.Is(err, community.ErrExpired) {
			status = http.StatusBadRequest
			page.Error = T("activation.expired")
		}
	}
	s.show(w, status, ss, page)
}
func (s *Server) showActivation(w http.ResponseWriter, r *http.Request, ss webauth.Session) {
	s.activationView(w, r, ss, nil)
}
func (s *Server) beginActivation(w http.ResponseWriter, r *http.Request, ss webauth.Session) {
	if s.Activation == nil {
		http.NotFound(w, r)
		return
	}
	name := s.HostOS
	if name == "" {
		name, _ = osRelease("/etc/os-release")
	}
	if name == "" {
		name = "Linux"
	}
	if err := s.Activation.Begin(r.Context(), name); err != nil {
		s.activationView(w, r, ss, err)
		return
	}
	http.Redirect(w, r, "/activation", http.StatusSeeOther)
}
func (s *Server) pollActivation(w http.ResponseWriter, r *http.Request, ss webauth.Session) {
	if s.Activation == nil {
		http.NotFound(w, r)
		return
	}
	if err := s.Activation.Poll(r.Context()); err != nil {
		s.activationView(w, r, ss, err)
		return
	}
	if v, err := s.Activation.Status(); err == nil && v.Active && v.Code == "" {
		http.Redirect(w, r, "/dashboard", http.StatusSeeOther)
		return
	}
	http.Redirect(w, r, "/activation", http.StatusSeeOther)
}
