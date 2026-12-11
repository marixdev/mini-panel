package web

// English text of the terminal.
func init() {
	for k, v := range map[string]string{
		"tab.terminal":              "Terminal",
		"term.hint":                 "Signed in as the website account.",
		"term.connecting":           "Connecting…",
		"term.connected":            "Connected",
		"term.closed":               "Session ended",
		"term.failed":               "Connection failed",
		"term.off":                  "Enable SSH/SFTP access for this website first in the tab",
		"term.loginfail":            "Cannot sign in as the website account. Check the panel key in the SSH/SFTP tab.",
		"term.toomany":              "Too many terminals open. Close some and try again.",
		"term.snippets":             "Saved commands",
		"term.snippets.add":         "New saved command",
		"term.snippets.insert":      "Insert into terminal",
		"term.snippets.invalid":     "Enter a name and one line of command text without control characters.",
		"term.snippets.unavailable": "Could not read or save commands on the server.",
		"site.insights.hint":        "Measure the website with Google Lighthouse on mobile or desktop.",
		"site.insights.open":        "Open performance test",
		"site.insights.mobile":      "Mobile",
		"site.insights.desktop":     "Desktop",
		"site.insights.score":       "Performance score",

		"site.insights.error":       "Google did not return a report. Try again or open the report on Google.",
		"site.insights.quota":       "The PageSpeed API quota is exhausted. An administrator can add a dedicated API key, or you can open PageSpeed Insights on Google.",
		"site.insights.key.error":   "Check the API key, PageSpeed Insights API access, and the key restrictions in Google Cloud.",
		"site.insights.audit.error": "Lighthouse could not complete this measurement. Open PageSpeed Insights on Google for details.",
		"site.insights.google":      "Open PageSpeed Insights on Google",
		"site.insights.key.set":     "Saved",
		"site.dns.hint":             "Connect an API token with Zone Read and DNS Edit for the zones you want to manage.",
		"site.dns.error":            "Cloudflare DNS could not complete the request. Check the token, zone and record fields.",
		"page.cloudflare-dns":       "Cloudflare DNS",
		"site.dns.legacy":           "Use an existing website connection",
		"site.dns.open":             "Open zone",
		"site.dns.connect":          "Connect Cloudflare",
		"site.dns.disconnect":       "Disconnect",
		"site.dns.add":              "Add DNS record",
		"site.dns.value":            "Value",
		"site.dns.priority":         "Priority",
		"site.dns.confirm":          "Confirm deleting this record",
		"term.history.notice":       "Administrators can see commands submitted at the Bash prompt for up to 72 hours.",
		"term.history":              "Command history",
		"term.history.retention":    "Commands submitted at the website Bash prompt in the last 72 hours. Times are shown in UTC.",
		"term.history.empty":        "No commands recorded.",
		"term.history.error":        "Could not read command history.",
	} {
		en[k] = v
	}
}
