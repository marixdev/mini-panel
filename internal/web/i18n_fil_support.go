package web

func init() {
	for k, v := range map[string]string{
		"page.support":        "Support Center",
		"support.activate":    "I-activate ang Mini Panel para magamit ang suporta.",
		"support.unavailable": "Pansamantalang hindi available ang suporta. Subukan muli.",
		"support.staff":       "Support team",
		"support.you":         "Ikaw",
		"support.reply":       "Sumagot",
		"support.privacy":     "Huwag isama ang mga password, pribadong key, o sensitibong datos ng website.",
		"support.send":        "Ipadala",
		"support.new":         "Bagong ticket",
		"support.subject":     "Paksa",
		"support.message":     "Ilarawan ang problema",
		"support.tickets":     "Mga ticket ko",
		"support.empty":       "Wala pang ticket.",
	} {
		fil[k] = v
	}
}
