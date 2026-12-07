package web

// English text of the sign-in, first-run and not-found pages.
func init() {
	for k, v := range map[string]string{
		"notfound.description":     "Diese Adresse existiert nicht oder hat sich geändert. Prüfen Sie die URL oder kehren Sie zur Startseite zurück.",
		"setup.description":        "Dies ist das einzige Konto für die Anmeldung bei Mini Panel. Wählen Sie Ihren Benutzernamen und Ihr Passwort.",
		"setup.password.hint":      "Mindestens 12 Zeichen. Sie können eine Passphrase verwenden.",
		"login.code.hint":          "Geben Sie den 6-stelligen Code aus Ihrer Authenticator-App ein.",
		"login.description":        "Melden Sie sich mit Ihrem Administratorkonto an, um fortzufahren.",
		"notfound.document.title":  "Seite nicht gefunden - Mini Panel",
		"setup.username.hint":      "nur Kleinbuchstaben, Zahlen und Bindestriche",
		"setup.submit":             "Konto erstellen und anmelden",
		"notfound.heading":         "Diese Seite wurde nicht gefunden",
		"login.document.title":     "Anmelden - Mini Panel",
		"setup.heading":            "Erstellen Sie Ihr Konto.",
		"foot.cpu":                 "%s CPU",
		"foot.ram":                 "%s RAM",
		"login.heading":            "Melden Sie sich bei Ihrem Panel an.",
		"setup.document.title":     "Mini Panel einrichten",
		"notfound.back":            "Zurück",
		"setup.badge":              "ERSTEINRICHTUNG",
		"login.code.heading":       "Geben Sie Ihren Bestätigungscode ein.",
		"setup.password.confirm":   "Passwort bestätigen",
		"setup.locked":             "Öffnen Sie diese Seite über den Einrichtungslink, der am Ende der Installation ausgegeben wurde. Falls Sie ihn nicht mehr haben, melden Sie sich per SSH am Server an und führen Sie Folgendes aus:",
		"setup.locked.hint":        "Der Link funktioniert nur, bis das erste Konto erstellt wurde.",
		"notfound.home":            "Zur Startseite",
		"auth.username":            "Benutzername",
		"auth.password.show.label": "Passwort anzeigen",
		"auth.skip":                "Zum Formular springen",
		"auth.code":                "Bestätigungscode",
		"auth.signin":              "Anmelden",
		"auth.confirm":             "Bestätigen",
		"auth.password":            "Passwort",
		"auth.password.show":       "Anzeigen",
		"auth.password.hide":       "Ausblenden",
		"language.label":           "Sprache",
	} {
		de[k] = v
	}
}
