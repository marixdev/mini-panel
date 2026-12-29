package web

func init() {
	for k, v := range map[string]string{
		"page.sqlitebrowse":     "SQLite",
		"sqlite.browser.open":   "Ansehen",
		"sqlite.browser.note":   "Schreibgeschützte Vorschau: bis zu 50 Tabellen, 20 Spalten und 20 Zeilen. Lange Werte werden gekürzt.",
		"sqlite.browser.tables": "Tabellen",
		"sqlite.browser.error":  "SQLite-Vorschau konnte nicht geöffnet werden.",
		"sqlite.note":           "SQLite-Datenbanken werden außerhalb des öffentlichen Webverzeichnisses gespeichert und in neue signierte Sicherungen aufgenommen. Die Bearbeitung im Browser ist noch nicht verfügbar.",
		"sqlite.restore.new":    "Neue Datenbank-ID",
		"sqlite.confirm.site":   "Website-Namen bestätigen",
	} {
		de[k] = v
	}
}
