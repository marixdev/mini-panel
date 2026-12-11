package web

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"mpn/internal/webauth"
)

const terminalHistoryRetention = 72 * time.Hour

type terminalHistoryRow struct {
	At                             time.Time
	Site, SiteUser, Actor, Command string
}

func (s *Server) terminalHistory(w http.ResponseWriter, r *http.Request, ss webauth.Session) {
	row, status, msg := s.findSiteText(translatorForWriter(w), r.PathValue("name"))
	if status != 0 {
		http.Error(w, msg, status)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	entries, err := s.updateTerminalHistory(nil)
	if err != nil {
		http.Error(w, translatorForWriter(w)("term.history.error"), http.StatusInternalServerError)
		return
	}
	entries = slices.DeleteFunc(entries, func(e terminalHistoryRow) bool { return e.Site != row.Name || e.SiteUser != row.User })
	slices.Reverse(entries)
	s.show(w, http.StatusOK, ss, view{Page: "site", Site: row, Tab: "terminal-history", TerminalHistory: entries})
}

func (s *Server) updateTerminalHistory(entry *terminalHistoryRow) ([]terminalHistoryRow, error) {
	if s.Sessions.File == "" {
		return nil, nil
	}
	s.historyMu.Lock()
	defer s.historyMu.Unlock()
	path := filepath.Join(filepath.Dir(s.Sessions.File), "terminal-history.json")
	var rows []terminalHistoryRow
	data, err := os.ReadFile(path)
	if err == nil {
		err = json.Unmarshal(data, &rows)
	}
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}
	before := len(rows)
	cutoff := time.Now().Add(-terminalHistoryRetention)
	rows = slices.DeleteFunc(rows, func(e terminalHistoryRow) bool { return !e.At.After(cutoff) })
	if entry != nil {
		rows = append(rows, *entry)
		// Bound disk usage on busy machines.
		if len(rows) > 2000 {
			rows = rows[len(rows)-2000:]
		}
	}
	if entry != nil || len(rows) != before {
		data, err := json.Marshal(rows)
		if err != nil {
			return nil, err
		}
		if err := webauth.WriteOwned(path, data, -1, -1); err != nil {
			return nil, err
		}
	}
	return rows, nil
}

// RunTerminalHistory expires records independently of terminal traffic.
func (s *Server) RunTerminalHistory(ctx context.Context) {
	ticker := time.NewTicker(time.Minute)
	defer ticker.Stop()
	for {
		if _, err := s.updateTerminalHistory(nil); err != nil {
			log.Print("could not expire terminal history: ", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

type terminalActorKey struct{}

// Bash expands PS0 after reading a complete interactive command and before running it.
// A private frame on the PTY carries that history entry without recording input at program prompts.
func terminalAuditShell() (start string, prefix []byte) {
	var nonce [16]byte
	if _, err := rand.Read(nonce[:]); err != nil {
		return "", nil
	}
	marker := "MPN-TERM-" + hex.EncodeToString(nonce[:]) + ":"
	rc := `
if [ -r /etc/profile ]; then . /etc/profile; fi
for _mpn_profile in ~/.bash_profile ~/.bash_login ~/.profile; do
    if [ -r "$_mpn_profile" ]; then . "$_mpn_profile"; break; fi
done
unset HISTFILE HISTIGNORE HISTCONTROL
HISTSIZE=1000
set -o history
shopt -s cmdhist lithist promptvars
_mpn_record_command() {
    local entry
    entry=$(HISTTIMEFORMAT= builtin history 1)
    if [[ $entry =~ ^[[:blank:]]*[0-9]+[[:blank:]][[:blank:]](.*)$ ]]; then
        printf '\033]777;` + marker + `'
        printf '%s' "${BASH_REMATCH[1]:0:4096}" | /usr/bin/base64 -w0
        printf '\007'
    fi
}
PS0='$(_mpn_record_command)'`
	return "exec /bin/bash --rcfile <(printf '%s' '" + strings.ReplaceAll(rc, "'", "'\"'\"'") + "') -i",
		[]byte("\x1b]777;" + marker)
}

type terminalFrameReader struct {
	prefix, pending []byte
}

// strip sends plain PTY bytes through unchanged and consumes only complete frames for this session.
func (f *terminalFrameReader) strip(data []byte, record func(string)) []byte {
	if len(f.prefix) == 0 {
		return data
	}
	f.pending = append(f.pending, data...)
	var plain []byte
	for len(f.pending) > 0 {
		start := bytes.Index(f.pending, f.prefix)
		if start < 0 {
			keep := min(len(f.pending), len(f.prefix)-1)
			for keep > 0 && !bytes.HasPrefix(f.prefix, f.pending[len(f.pending)-keep:]) {
				keep--
			}
			plain = append(plain, f.pending[:len(f.pending)-keep]...)
			f.pending = f.pending[len(f.pending)-keep:]
			break
		}
		plain = append(plain, f.pending[:start]...)
		f.pending = f.pending[start:]
		end := bytes.IndexByte(f.pending[len(f.prefix):], '\a')
		if end < 0 && len(f.pending) <= len(f.prefix)+22000 {
			break
		}
		if end < 0 {
			f.pending = f.pending[len(f.prefix):]
			continue
		}
		raw, err := base64.StdEncoding.DecodeString(string(f.pending[len(f.prefix) : len(f.prefix)+end]))
		if err == nil && len(raw) > 0 && len(raw) <= 16384 {
			record(string(raw))
		}
		f.pending = f.pending[len(f.prefix)+end+1:]
	}
	return plain
}
