package web

import (
	"crypto/rand"
	"encoding/hex"
	"net/http"
	"strconv"

	"mpn/internal/community"
	"mpn/internal/webauth"
)

type supportView struct {
	Active                    bool
	Tickets                   []community.Ticket
	Ticket                    *community.Ticket
	RequestID, Title, Content string
	Page, Prev, Next          int
	HasPrev, HasNext          bool
}

func (s *Server) supportPages(mux routeMux) {
	mux.HandleFunc("GET /support", s.auth(s.supportList))
	mux.HandleFunc("GET /support/{tid}", s.auth(s.supportTicket))
	mux.HandleFunc("POST /support/create", s.auth(s.supportCreate))
	mux.HandleFunc("POST /support/{tid}/reply", s.auth(s.supportReply))
}
func (s *Server) supportReady(w http.ResponseWriter, r *http.Request, ss webauth.Session) bool {
	if s.Activation == nil {
		http.NotFound(w, r)
		return false
	}
	status, err := s.Activation.Status()
	if err != nil || !status.Active {
		s.show(w, http.StatusOK, ss, view{Page: "support", Support: &supportView{}})
		return false
	}
	return true
}
func supportPage(r *http.Request) int {
	p, _ := strconv.Atoi(r.URL.Query().Get("page"))
	if p < 0 || p > 1000 {
		return 0
	}
	return p
}
func (s *Server) supportShow(w http.ResponseWriter, ss webauth.Session, v *supportView, err error) {
	v.Active = true
	page := view{Page: "support", Support: v}
	status := http.StatusOK
	if err != nil {
		status = http.StatusServiceUnavailable
		page.Error = translatorForWriter(w)("support.unavailable")
	}
	s.show(w, status, ss, page)
}
func requestID() string {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return ""
	}
	return hex.EncodeToString(b[:])
}
func (s *Server) supportList(w http.ResponseWriter, r *http.Request, ss webauth.Session) {
	if !s.supportReady(w, r, ss) {
		return
	}
	p := supportPage(r)
	tickets, err := s.Activation.Tickets(r.Context(), p)
	s.supportShow(w, ss, &supportView{Tickets: tickets, RequestID: requestID(), Page: p, Prev: p - 1, Next: p + 1, HasPrev: p > 0, HasNext: len(tickets) == 25 && p < 1000}, err)
}
func (s *Server) supportTicket(w http.ResponseWriter, r *http.Request, ss webauth.Session) {
	if !s.supportReady(w, r, ss) {
		return
	}
	p := supportPage(r)
	ticket, err := s.Activation.Ticket(r.Context(), r.PathValue("tid"), p)
	v := &supportView{Page: p, Prev: p - 1, Next: p + 1, HasPrev: p > 0, HasNext: len(ticket.Posts) == 50 && p < 1000}
	if err == nil && ticket.TID == r.PathValue("tid") {
		v.Ticket = &ticket
	} else {
		err = community.ErrUnavailable
	}
	s.supportShow(w, ss, v, err)
}
func (s *Server) supportCreate(w http.ResponseWriter, r *http.Request, ss webauth.Session) {
	if !s.supportReady(w, r, ss) {
		return
	}
	title, content, id := r.PostFormValue("title"), r.PostFormValue("content"), r.PostFormValue("request_id")
	tid, err := s.Activation.CreateTicket(r.Context(), title, content, id)
	if err != nil {
		s.supportShow(w, ss, &supportView{RequestID: id, Title: title, Content: content}, err)
		return
	}
	http.Redirect(w, r, "/support/"+tid, http.StatusSeeOther)
}
func (s *Server) supportReply(w http.ResponseWriter, r *http.Request, ss webauth.Session) {
	if !s.supportReady(w, r, ss) {
		return
	}
	tid := r.PathValue("tid")
	content := r.PostFormValue("content")
	if err := s.Activation.ReplyTicket(r.Context(), tid, content); err != nil {
		ticket, e := s.Activation.Ticket(r.Context(), tid, 0)
		v := &supportView{Content: content}
		if e == nil && ticket.TID == tid {
			v.Ticket = &ticket
		}
		s.supportShow(w, ss, v, err)
		return
	}
	http.Redirect(w, r, "/support/"+tid, http.StatusSeeOther)
}
