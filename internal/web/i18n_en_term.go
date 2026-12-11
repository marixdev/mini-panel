package web

// English text of the terminal.
func init() {
	for k, v := range map[string]string{
		"tab.terminal":              "Terminal",
		"term.hint":                 "Signed in as the website account. The panel does not store what you type or see here.",
		"term.connecting":           "Connecting…",
		"term.connected":            "Connected",
		"term.closed":               "Session ended",
		"term.failed":               "Connection failed",
		"term.off":                  "Enable SSH/SFTP access for this website first in the tab",
		"term.loginfail":            "Cannot sign in as the website account. Check the panel key in the SSH/SFTP tab.",
		"term.toomany":              "Too many terminals open. Close some and try again.",
		"term.snippets":             "Saved commands",
		"term.snippets.hint":        "Saved in this browser for this website and panel account. Insert at the shell prompt, review the line, then press Enter.",
		"term.snippets.insert":      "Insert into terminal",
		"term.snippets.invalid":     "Enter a name and one line of command text without control characters.",
		"term.snippets.unavailable": "Could not read or save commands in this browser.",
	} {
		en[k] = v
	}
}
