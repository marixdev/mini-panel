package web

// English text of the terminal.
func init() {
	for k, v := range map[string]string{
		"tab.terminal":              "Terminal",
		"term.hint":                 "Angemeldet als Website-Konto.",
		"term.connecting":           "Verbindung wird hergestellt…",
		"term.connected":            "Verbunden",
		"term.closed":               "Sitzung beendet",
		"term.failed":               "Verbindung fehlgeschlagen",
		"term.off":                  "Aktivieren Sie zuerst den SSH/SFTP-Zugang für diese Website im Tab",
		"term.loginfail":            "Anmeldung als Website-Konto nicht möglich. Prüfen Sie den Panel-Schlüssel im Tab „SSH/SFTP“.",
		"term.toomany":              "Zu viele Terminals geöffnet. Schließen Sie einige und versuchen Sie es erneut.",
		"term.snippets":             "Gespeicherte Befehle",
		"term.snippets.add":         "Neuer gespeicherter Befehl",
		"term.snippets.insert":      "Ins Terminal einfügen",
		"term.snippets.invalid":     "Einen Namen und einen einzeiligen Befehl ohne Steuerzeichen eingeben.",
		"term.snippets.unavailable": "Befehle konnten auf dem Server nicht gelesen oder gespeichert werden.",
		"site.insights.hint":        "Website mit Google Lighthouse messen.",
		"site.insights.open":        "Leistung prüfen",
		"site.insights.mobile":      "Mobil",
		"site.insights.desktop":     "Desktop",
		"site.insights.score":       "Leistungswert",

		"site.insights.error":       "Google hat keinen Bericht geliefert.",
		"site.insights.quota":       "Das PageSpeed-Kontingent ist erschöpft. Verwenden Sie einen eigenen API-Schlüssel oder öffnen Sie Google.",
		"site.insights.key.error":   "Prüfen Sie API-Schlüssel und Zugriffsrechte in Google Cloud.",
		"site.insights.audit.error": "Lighthouse konnte die Messung nicht abschließen.",
		"site.insights.google":      "PageSpeed Insights bei Google öffnen",
		"site.insights.key.set":     "Gespeichert",
		"site.dns.hint":             "Verbinden Sie ein API-Token mit Zone Read und DNS Edit für die gewünschten Zonen.",
		"site.dns.error":            "Cloudflare-Anfrage fehlgeschlagen. Token und Eintrag prüfen.",
		"page.cloudflare-dns":       "Cloudflare DNS",
		"site.dns.legacy":           "Vorhandene Website-Verbindung verwenden",
		"site.dns.open":             "Zone öffnen",
		"site.dns.connect":          "Cloudflare verbinden",
		"site.dns.disconnect":       "Verbindung trennen",
		"site.dns.add":              "DNS-Eintrag hinzufügen",
		"site.dns.value":            "Wert",
		"site.dns.priority":         "Priorität",
		"site.dns.confirm":          "Löschen bestätigen",
		"term.history.notice":       "Administratoren sehen Bash-Befehle bis zu 72 Stunden lang.",
		"term.history":              "Befehlsverlauf",
		"term.history.retention":    "Bash-Befehle der letzten 72 Stunden. Zeiten in UTC.",
		"term.history.empty":        "Keine Befehle aufgezeichnet.",
		"term.history.error":        "Verlauf konnte nicht gelesen werden.",
	} {
		de[k] = v
	}
}
