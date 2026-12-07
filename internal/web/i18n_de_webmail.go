package web

// English text of the web mail card of a website.
func init() {
	for k, v := range map[string]string{
		"act.webmail":  "Webmail für Website %s ändern",
		"wm.title":     "Webmail auf dieser Domain",
		"wm.sub":       "Lesen und senden Sie E-Mails unter dem Pfad /webmail/ dieser Website. Keine zusätzliche Domain und kein zusätzliches Zertifikat nötig. Funktioniert auch auf Subdomains.",
		"wm.on":        "Aktiviert",
		"wm.off":       "Deaktiviert",
		"wm.btn.on":    "Webmail aktivieren",
		"wm.btn.off":   "Webmail deaktivieren",
		"wm.note":      "Melden Sie sich mit Ihrer vollständigen E-Mail-Adresse und dem Postfachpasswort von einer beliebigen Domain an. Webmail teilt sich den Origin der Website: Sicherheitslücken in der Website könnten E-Mails für Angreifer zugänglich machen. Aktivieren Sie es nur auf vertrauenswürdigen Websites.",
		"wm.needs.ssl": "Aktivieren Sie zuerst SSL für diese Website; Passwörter dürfen nicht über eine unsichere Verbindung eingegeben werden.",
		"wm.custom":    "Diese Website verwendet einen benutzerdefinierten vHost. Fügen Sie die /webmail/-Konfiguration manuell hinzu.",
		"wm.err.ssl":   "Aktivieren Sie zuerst SSL: Webmail erfordert HTTPS.",
		"wm.err.off":   "Aktivieren Sie zuerst den Mailserver und Webmail auf der Seite E-Mail.",
		"wm.err.old":   "Die installierte Webmail-Version unterstützt /webmail/ nicht. Deaktivieren und aktivieren Sie Webmail auf der Seite E-Mail erneut, um sie zu aktualisieren.",
	} {
		de[k] = v
	}
}
