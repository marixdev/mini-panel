package web

func init() {
	for k, v := range map[string]string{
		"sqlite.note":         "SQLite-Datenbanken werden außerhalb des öffentlichen Webverzeichnisses gespeichert und in neue signierte Sicherungen aufgenommen. Die Bearbeitung im Browser ist noch nicht verfügbar.",
		"sqlite.restore.new":  "Neue Datenbank-ID",
		"sqlite.confirm.site": "Website-Namen bestätigen",
	} {
		de[k] = v
	}
}
