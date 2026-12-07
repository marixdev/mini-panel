package web

// English text of the page that adds the DNS records of a mail domain to Cloudflare.
func init() {
	for k, v := range map[string]string{
		"page.emailcf":          "DNS über Cloudflare hinzufügen",
		"act.mail.cf":           "DNS-Einträge für die Mail-Domain %s zu Cloudflare hinzufügen",
		"mail.cf.btn":           "DNS über Cloudflare hinzufügen",
		"mail.cf.back":          "Zurück zu E-Mail",
		"mail.cf.title":         "DNS-Einträge zu Cloudflare hinzufügen",
		"mail.cf.sub":           "Die Domain %s verwendet Cloudflare-Nameserver. Das Panel kann die folgenden Einträge für Sie hinzufügen.",
		"mail.cf.recs":          "Hinzuzufügende Einträge",
		"mail.cf.hostnote":      "Wenn für den Mail-Hostnamen %s kein A-Record existiert und dieser Server eine öffentliche IP hat, wird zusätzlich ein A-Record ohne Proxy hinzugefügt. Vorhandene Einträge bleiben erhalten.",
		"mail.cf.token.title":   "Dem Panel erlauben, das DNS dieser Domain zu bearbeiten",
		"mail.cf.step1.a":       "Öffnen Sie die Seite zum Erstellen von API-Tokens bei Cloudflare:",
		"mail.cf.step2":         "Wählen Sie Create Token und dann die Vorlage Edit zone DNS.",
		"mail.cf.step3":         "Wählen Sie unter Zone Resources die Zone %s. Erforderliche Berechtigungen: Zone · DNS · Edit und Zone · Zone · Read.",
		"mail.cf.step4":         "Erstellen Sie das Token und fügen Sie es unten ein. Löschen Sie es nach der Verwendung bei Cloudflare.",
		"mail.cf.token":         "API-Token",
		"mail.cf.token.hint":    "Wird nur für diesen Vorgang verwendet und nie auf dem Server gespeichert.",
		"mail.cf.add":           "Einträge hinzufügen",
		"mail.cf.zone":          "Zone: %s",
		"mail.cf.st.added":      "Hinzugefügt",
		"mail.cf.st.exists":     "Existiert bereits",
		"mail.cf.st.conflict":   "Konflikt mit vorhandenem Eintrag",
		"mail.cf.st.failed":     "Fehlgeschlagen",
		"mail.cf.nohostip":      "Keine öffentliche IP erkannt; der A-Eintrag für %s wurde nicht hinzugefügt. Fügen Sie ihn manuell hinzu.",
		"mail.cf.conflict":      "Ein bestehender Eintrag steht im Konflikt. Das Panel überschreibt oder löscht ihn nicht. Prüfen und ändern Sie ihn manuell in Cloudflare.",
		"mail.cf.err.token":     "Ungültiges API-Token. Verwenden Sie 20–128 Buchstaben, Ziffern, Unterstriche oder Bindestriche.",
		"mail.cf.err.nodomain":  "Diese Domain wurde dem Mailserver nicht hinzugefügt.",
		"mail.cf.err.badtoken":  "Cloudflare hat dieses API-Token abgelehnt. Prüfen Sie das Token.",
		"mail.cf.err.noperm":    "Unzureichende Token-Berechtigungen. Erteilen Sie Zone · DNS · Bearbeiten und Zone · Zone · Lesen für die richtige Zone.",
		"mail.cf.err.nozone":    "Das Token hat keinen Zugriff auf eine Zone für diese Domain. Wählen Sie beim Erstellen die richtige Zone aus.",
		"mail.cf.err.ratelimit": "Cloudflare-Ratenlimit erreicht. Versuchen Sie es in einer Minute erneut.",
		"mail.cf.err.network":   "Von diesem Server aus kann keine Verbindung zu Cloudflare hergestellt werden.",
		"mail.cf.err.off":       "Aktivieren Sie zuerst den Mailserver.",
	} {
		de[k] = v
	}
}
