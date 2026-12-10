package web

func init() {
	for k, v := range map[string]string{
		"page.dashboard":        "Overview",
		"ui.operations":         "Operations",
		"ui.protection":         "Protection",
		"ui.observability":      "Monitoring",
		"ui.system":             "System",
		"ui.keys":               "Keyboard shortcuts",
		"ui.keys.single":        "Enable single-key shortcuts",
		"ui.search":             "Quick search",
		"ui.search.placeholder": "Find a page or website…",
		"ui.search.empty":       "No matching results.",
		"ui.close":              "Close",
		"ui.open.source":        "Open source control panel",
		"ui.recent":             "Recent activity",
		"ui.server":             "Server information",
		"ui.os":                 "Operating system",
		"ui.view.all":           "View all",
	} {
		en[k] = v
	}
}
