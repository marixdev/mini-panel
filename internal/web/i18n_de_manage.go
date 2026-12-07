package web

// English text of the site list button and the cards at the end of the Overview tab.
func init() {
	for k, v := range map[string]string{
		"sites.manage": "Verwalten",
		"ov.del.title": "Website löschen",
		"ov.del.d":     "Die Dateien, Datenbanken, das Systemkonto und die Konfiguration dieser Website werden dauerhaft gelöscht. Dies kann nicht rückgängig gemacht werden.",
		"ov.del.btn":   "Website löschen",
		"ps.title":     "Website-Beschleunigung",
		"ps.sub":       "HTML, CSS und JS automatisch minimieren und Bilder auf dem Server optimieren, für schnellere Seiten ohne Änderungen an Ihrem Code.",
		"ps.on":        "Aktiviert",
		"ps.off":       "Deaktiviert",
		"ps.gzip":      "HTML, CSS und JS vor dem Senden an den Browser minimieren und komprimieren",
		"ps.cache":     "Bilder optimieren und konvertieren (PNG→JPEG/WebP), um die Größe zu verringern",
		"ps.btn.on":    "Beschleunigung aktivieren",
		"ps.btn.off":   "Beschleunigung deaktivieren",
		"ps.note":      "Optimierte Dateien werden zwischengespeichert. Die erste Anfrage kann langsamer sein, nachfolgende Anfragen sind schneller.",
		"ps.custom":    "Diese Website verwendet im Tab vHost eine benutzerdefinierte nginx-Konfiguration. Fügen Sie dort pagespeed-Direktiven hinzu oder stellen Sie die Standardkonfiguration wieder her.",
		"act.speed":    "Beschleunigungseinstellungen für die Website %s ändern",
	} {
		de[k] = v
	}
}
