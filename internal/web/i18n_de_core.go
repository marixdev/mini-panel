package web

// English text of the shell of every page: the name, the navigation, the sign-in form and the errors of the first-run page.
func init() {
	for k, v := range map[string]string{
		"app.name":         "Mini Panel",
		"theme.toggle":     "Zwischen hellem und dunklem Design wechseln",
		"nav.main":         "Hauptnavigation",
		"nav.skip":         "Zum Inhalt springen",
		"login.title":      "Anmelden",
		"login.wrong":      "Benutzername oder Passwort ist falsch.",
		"login.locked":     "Zu viele fehlgeschlagene Versuche. Versuchen Sie es in %d Sekunden erneut.",
		"page.login":       "Anmelden",
		"page.setup":       "Mini Panel einrichten",
		"page.notfound":    "Seite nicht gefunden",
		"setup.err.user":   "Ungültiger Benutzername. Verwenden Sie Kleinbuchstaben, Ziffern, Bindestriche oder Unterstriche und beginnen Sie mit einem Buchstaben.",
		"setup.err.short":  "Das Passwort muss mindestens %d Zeichen enthalten.",
		"setup.err.long":   "Das Passwort ist zu lang (maximal 256 Zeichen).",
		"setup.err.match":  "Die Passwörter stimmen nicht überein.",
		"setup.err.hash":   "Das Passwort konnte nicht gehasht werden. Bitte versuchen Sie es erneut.",
		"setup.err.nosave": "Das Konto kann nicht gespeichert werden: Der Kontospeicher wurde nicht konfiguriert.",
		"setup.err.write":  "Das Konto konnte nicht gespeichert werden: %s",
	} {
		de[k] = v
	}
}
