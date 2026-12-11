package web

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"mpn/internal/access"
	"mpn/internal/webauth"
)

type terminalSnippet struct {
	ID      string `json:"id"`
	Title   string `json:"title"`
	Command string `json:"command"`
}

var terminalSnippetID = regexp.MustCompile(`^[0-9]{1,10}(-[0-9]{1,10}){3}$`)

func validTerminalSnippet(item terminalSnippet) bool {
	return terminalSnippetID.MatchString(item.ID) &&
		utf8.ValidString(item.Title) && strings.TrimSpace(item.Title) != "" && utf8.RuneCountInString(item.Title) <= 80 &&
		utf8.ValidString(item.Command) && strings.TrimSpace(item.Command) != "" && utf8.RuneCountInString(item.Command) <= 2048 &&
		!strings.ContainsFunc(item.Command, func(r rune) bool {
			return unicode.IsControl(r) || r == '\u2028' || r == '\u2029'
		})
}

func (s *Server) terminalSnippets(w http.ResponseWriter, r *http.Request, ss webauth.Session) {
	w.Header().Set("Cache-Control", "no-store")
	row, status, msg := s.findSiteText(translatorForWriter(w), r.PathValue("name"))
	if status != 0 {
		http.Error(w, msg, status)
		return
	}
	if !access.Enabled(s.passwdFile(), row.User) {
		http.Error(w, "website SSH is disabled", http.StatusForbidden)
		return
	}
	if s.Sessions.File == "" {
		http.Error(w, "snippet storage unavailable", http.StatusServiceUnavailable)
		return
	}
	scope := sha256.Sum256([]byte(ss.User + "\x00" + row.Name + "\x00" + row.User))
	path := filepath.Join(filepath.Dir(s.Sessions.File), fmt.Sprintf("terminal-snippets-%x.json", scope))

	s.snippetsMu.Lock()
	defer s.snippetsMu.Unlock()
	items := []terminalSnippet{}
	data, err := os.ReadFile(path)
	if err == nil {
		err = json.Unmarshal(data, &items)
	}
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		http.Error(w, "snippet storage unavailable", http.StatusInternalServerError)
		return
	}

	if r.Method == http.MethodPost {
		item := terminalSnippet{
			ID: r.PostFormValue("id"), Title: strings.TrimSpace(r.PostFormValue("title")),
			Command: r.PostFormValue("command"),
		}
		action := r.PostFormValue("action")
		if !terminalSnippetID.MatchString(item.ID) || (action != "delete" && !validTerminalSnippet(item)) {
			http.Error(w, "invalid snippet", http.StatusBadRequest)
			return
		}
		index := slices.IndexFunc(items, func(saved terminalSnippet) bool { return saved.ID == item.ID })
		switch action {
		case "add":
			// Keep the server copy if a browser retries a save or imports an older version.
			if index < 0 {
				if len(items) >= 100 {
					http.Error(w, "snippet limit reached", http.StatusConflict)
					return
				}
				items = slices.Insert(items, 0, item)
			}
		case "edit":
			if index < 0 {
				http.NotFound(w, r)
				return
			}
			items[index] = item
		case "delete":
			if index >= 0 {
				items = slices.Delete(items, index, index+1)
			}
		default:
			http.Error(w, "invalid snippet action", http.StatusBadRequest)
			return
		}
		data, err = json.Marshal(items)
		if err != nil || webauth.WriteOwned(path, data, -1, -1) != nil {
			http.Error(w, "snippet storage unavailable", http.StatusInternalServerError)
			return
		}
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(items)
}
