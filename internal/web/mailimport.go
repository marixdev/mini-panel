package web

import (
	"crypto/rand"
	"fmt"
	"io"
	"net/http"
	"path/filepath"
	"strings"

	"mpn/internal/ctl"
	"mpn/internal/mail"
	"mpn/internal/webauth"
)

func (s *Server) mailBoxImport(w http.ResponseWriter, r *http.Request, ss webauth.Session) {
	T := translatorForWriter(w)
	f, header, err := r.FormFile("import")
	if err != nil {
		s.mailRefuse(w, r, ss, T("mail.import.hint"))
		return
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, mail.ImportBytes+1))
	if err != nil {
		s.mailRefuse(w, r, ss, T("mail.import.hint"))
		return
	}
	// The wrapper checks the same domain passed to the parser. Every row
	// must belong to it before making the first privileged request.
	boxes, err := mail.ParseMailboxImport(filepath.Ext(header.Filename), data, formMailDomain(r))
	if err != nil {
		s.mailRefuse(w, r, ss, err.Error())
		return
	}
	res := &result{OK: true, Title: T("mail.import"), Back: mailBackOf(r)}
	var output strings.Builder
	for _, box := range boxes {
		if r.Context().Err() != nil {
			break
		}
		pw := box.Password
		if pw == "" {
			pw = rand.Text()
		}
		reply, err := s.askText(T, ctl.Request{Op: "mail.boxadd", MailAddress: box.Address, MailPassword: pw, MailQuota: box.QuotaMB, Actor: s.clientAddr(r)})
		if err != nil || !reply.OK {
			res.OK = false
			fmt.Fprintf(&output, "%s — %s\n", box.Address, T("mail.fail"))
			continue
		}
		if box.Password == "" {
			fmt.Fprintf(&output, "%s — %s\n", box.Address, pw)
		} else {
			fmt.Fprintf(&output, "%s — OK\n", box.Address)
		}
	}
	res.Output = output.String()
	s.finish(w, r, res)
}
