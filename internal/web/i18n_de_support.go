package web

func init() {
	for k, v := range map[string]string{
		"page.support":        "Support-Center",
		"support.activate":    "Aktivieren Sie Mini Panel, um den Support zu nutzen.",
		"support.unavailable": "Support vorübergehend nicht verfügbar. Bitte erneut versuchen.",
		"support.staff":       "Support-Team",
		"support.you":         "Sie",
		"support.reply":       "Antwort",
		"support.privacy":     "Keine Passwörter, privaten Schlüssel oder sensiblen Website-Daten angeben.",
		"support.send":        "Senden",
		"support.new":         "Neues Ticket",
		"support.subject":     "Betreff",
		"support.message":     "Problem beschreiben",
		"support.tickets":     "Meine Tickets",
		"support.empty":       "Noch keine Tickets.",
	} {
		de[k] = v
	}
}
