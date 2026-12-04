package web

import (
	"crypto/subtle"
	"encoding/json"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"mpn/internal/ctl"
	"mpn/internal/dbadmin"
	"mpn/internal/webauth"
)

// Adminer is the web tool of the PostgreSQL databases, as phpMyAdmin is of the MariaDB and MySQL ones (pma.go), and it is opened the
// same way: a temporary role for one database, a ticket for one minute, a link to Adminer's own port that the plugin there trades at
// the panel over its socket, proving itself with a key of its own. It has its own key so that neither tool can trade the other's
// tickets, and its own store of tickets.

func (s *Server) adminerRoutes(mux routeMux) {
	mux.HandleFunc("POST /databases/adminer", s.auth(s.adminerOpen))
	// For the machine itself; the public nginx server of the panel answers 404 for the whole path (see installer.panelLocations).
	mux.HandleFunc("GET /_adminer/ticket", s.adminerTrade)
	mux.HandleFunc("GET /_adminer/end", s.adminerEnd)
}

func (s *Server) adminerOn() bool { return s.AdminerPort > 0 && len(s.AdminerKey) >= 32 }

func (s *Server) adminerOpen(w http.ResponseWriter, r *http.Request, ss webauth.Session) {
	T := translatorForWriter(w)
	if !s.adminerOn() {
		http.NotFound(w, r)
		return
	}
	name := r.PostFormValue("name")
	fail := func(msg string) {
		s.show(w, http.StatusBadGateway, ss, view{Page: "result", Result: &result{Title: T("adminer.title"), Error: msg, Back: "/"}})
	}
	if !dbadmin.ValidName(name) {
		s.show(w, http.StatusBadRequest, ss, view{Page: "result", Result: &result{Title: T("adminer.title"), Error: T("err.baddb"), Back: "/"}})
		return
	}
	resp, err := s.askText(T, ctl.Request{Op: "db.adminer", Name: name, Actor: s.clientAddr(r)})
	switch {
	case err != nil:
		fail(T("err.helper", err.Error()))
		return
	case !resp.OK:
		fail(pmaFailureText(T, resp))
		return
	}
	var visit struct {
		User, Password, Database string
		Expires                  int64
	}
	if json.Unmarshal([]byte(resp.Output), &visit) != nil || !dbadmin.ValidTempName(visit.User) || visit.Database != name {
		fail(T("err.badanswer"))
		return
	}
	id, err := newTicketID()
	now := time.Now()
	if err != nil || !s.adminerTickets.put(id, pmaTicket{visit.User, visit.Password, visit.Database, now.Add(pmaTicketTTL)}, now) {
		_, _ = s.askText(T, ctl.Request{Op: "db.adminerdrop", User: visit.User})
		fail(T("pma.busy"))
		return
	}
	s.adminerExpires.Store(visit.User, visit.Expires)
	target := url.URL{Scheme: "https", Host: hostOnly(r.Host) + ":" + strconv.Itoa(s.AdminerPort), Path: "/", RawQuery: url.Values{"mpn_ticket": {id}}.Encode()}
	s.show(w, 200, ss, view{Page: "pmaopen", PMALink: target.String(), PMAName: name, PMATool: "Adminer"})
}

func (s *Server) adminerKeyOK(r *http.Request) bool {
	return s.adminerOn() && subtle.ConstantTimeCompare([]byte(r.Header.Get("X-Mpn-Key")), s.AdminerKey) == 1
}

func (s *Server) adminerTrade(w http.ResponseWriter, r *http.Request) {
	if !s.adminerKeyOK(r) {
		http.NotFound(w, r)
		return
	}
	v, ok := s.adminerTickets.take(r.URL.Query().Get("t"), time.Now())
	if !ok {
		http.NotFound(w, r)
		return
	}
	// The moment the role ends, so the plugin ends the visit then too; the server refuses the role after it anyway (VALID UNTIL).
	exp := time.Now().Add(dbadmin.TempTTL).Unix()
	if e, ok := s.adminerExpires.LoadAndDelete(v.User); ok {
		exp = e.(int64)
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	_ = json.NewEncoder(w).Encode(map[string]any{"user": v.User, "password": v.Password, "database": v.Database, "expires": exp})
}

func (s *Server) adminerEnd(w http.ResponseWriter, r *http.Request) {
	T := translatorForWriter(w)
	u := r.URL.Query().Get("u")
	if !s.adminerKeyOK(r) || !dbadmin.ValidTempName(u) {
		http.NotFound(w, r)
		return
	}
	_, _ = s.askText(T, ctl.Request{Op: "db.adminerdrop", User: u})
	w.WriteHeader(http.StatusNoContent)
}
