package web

func init() {
	for k, v := range map[string]string{
		"page.sqlitebrowse":       "SQLite",
		"sqlite.browser.open":     "Verwalten",
		"sqlite.browser.note":     "Verknüpfte Zelle zum Bearbeiten wählen. Vorschau: bis zu 50 Tabellen, 20 Spalten und 20 Zeilen; lange Werte werden gekürzt.",
		"sqlite.browser.tables":   "Tabellen",
		"sqlite.browser.error":    "SQLite-Vorschau konnte nicht geöffnet werden.",
		"sqlite.note":             "SQLite-Datenbanken sind privat und in neuen signierten Sicherungen enthalten.",
		"sqlite.restore.new":      "Neue Datenbank-ID",
		"sqlite.confirm.site":     "Website-Namen bestätigen",
		"sqlite.path":             "Datenbankpfad",
		"sqlite.path.copy":        "Pfad kopieren",
		"sqlite.unavailable":      "SQLite zuerst unter Dienste installieren.",
		"sqlite.remove.warn":      "Datenbank dauerhaft löschen. Zuerst Anwendungen stoppen, Verbindungen schließen und eine Sicherung erstellen. Journal- oder WAL-Dateien verhindern das Löschen.",
		"sqlite.edit":             "Änderung speichern",
		"sqlite.value":            "Wert",
		"sqlite.edit.unsupported": "Diese Zelle ist nicht bearbeitbar (Binärdaten, generierte Spalte oder über 4096 Byte).",
		"sqlite.edit.error":       "Änderung konnte nicht gespeichert werden. Neu laden und erneut versuchen.",
	} {
		de[k] = v
	}
}
