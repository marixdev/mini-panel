package web

import (
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestTerminalAuditShellRecordsCommandsAndSkipsProgramInput(t *testing.T) {
	if _, err := os.Stat("/bin/bash"); err != nil {
		t.Skip("bash is unavailable")
	}
	script, prefix := terminalAuditShell()
	cmd := exec.Command("/bin/bash", "-c", script)
	cmd.Env = append(os.Environ(), "HOME="+t.TempDir(), "TERM=dumb")
	cmd.Stdin = strings.NewReader("read -r password\nprivate-input\nprintf '%s' \"$password\"\nexit\n")
	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("interactive Bash: %v: %q", err, output)
	}
	var commands []string
	filter := terminalFrameReader{prefix: prefix}
	for i := range output {
		filter.strip(output[i:i+1], func(command string) { commands = append(commands, command) })
	}
	want := []string{"read -r password", "printf '%s' \"$password\"", "exit"}
	if !slices.Equal(commands, want) {
		t.Fatalf("commands = %q, want %q", commands, want)
	}
}

func TestTerminalHistoryExpiresAndRequiresAdministrator(t *testing.T) {
	var srv *Server
	h, _, cookieAdmin, _ := setupWith(t, sitePageAnswers(), func(s *Server) {
		s.Sessions.File = filepath.Join(t.TempDir(), "sessions.json")
		srv = s
	})
	old := terminalHistoryRow{Site: "blog", SiteUser: "blog", Actor: "delegate", Command: "past-command-marker", At: time.Now().Add(-73 * time.Hour)}
	recent := terminalHistoryRow{Site: "blog", SiteUser: "blog", Actor: "delegate", Command: "git status", At: time.Now()}
	for _, item := range []terminalHistoryRow{old, recent} {
		if _, err := srv.updateTerminalHistory(&item); err != nil {
			t.Fatal(err)
		}
	}
	path := "/sites/blog/terminal/history"
	w := do(h, "GET", path, nil, cookie(cookieAdmin))
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), "git status") ||
		!strings.Contains(w.Body.String(), "delegate") || strings.Contains(w.Body.String(), "past-command-marker") ||
		strings.Contains(w.Body.String(), "tab.terminal-history") {
		t.Fatalf("administrator history: HTTP %d", w.Code)
	}
	token, _ := srv.Sessions.Create("delegate", false)
	delegate := &http.Cookie{Name: cookieAdmin.Name, Value: token}
	if w := do(h, "GET", path, nil, cookie(delegate)); w.Code == http.StatusOK || strings.Contains(w.Body.String(), "git status") {
		t.Fatalf("delegated history: HTTP %d", w.Code)
	}
}
