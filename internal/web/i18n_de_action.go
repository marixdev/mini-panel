package web

func init() {
	for k, v := range map[string]string{
		"action.group.site_extensions": "PHP-Erweiterungen ändern",
		"page.action2fa":               "Aktion bestätigen",
		"action.title":                 "Aktionsschutz",
		"action.scope":                 "Schutzumfang",
		"action.login":                 "Nur Anmeldung",
		"action.advanced":              "Anmeldung und ausgewählte Aktionen",
		"action.choose":                "Geschützte Aktionen",
		"action.scopehint":             "Wählen Sie Aktionen, die einen neuen Code erfordern. Bestehende Berechtigungen gelten weiterhin.",
		"action.fresh":                 "Verwenden Sie einen neuen Code. Bereits verwendete Codes sind ungültig.",
		"action.save":                  "Schutz speichern",
		"action.saved":                 "Aktionsschutz gespeichert",
		"action.invalid":               "Wählen Sie einen gültigen Umfang und mindestens eine Aktion.",
		"action.expired":               "Die Bestätigung ist abgelaufen oder ungültig. Starten Sie die Aktion erneut.",
		"action.locked":                "Zu viele Versuche oder ausstehende Aktionen. Versuchen Sie es später.",
		"action.wrong":                 "Ungültiger oder bereits verwendeter Code. Warten Sie auf den nächsten Code.",
		"action.confirmhint":           "Prüfen Sie die Aktion vor der Codeeingabe. Die Bestätigung läuft nach zwei Minuten ab.",
		"action.confirm":               "Bestätigen und fortfahren",
		"action.group.site_create":     "Websites erstellen",
		"action.group.site_delete":     "Websites löschen",
		"action.group.site_kind":       "Website-Typ ändern",
		"action.group.db_delete":       "Datenbanken löschen",
		"action.group.db_password":     "Datenbankpasswörter ändern",
		"action.group.backup_restore":  "Sicherungen wiederherstellen",
		"action.group.vhost":           "Nginx-Konfiguration bearbeiten",
		"action.group.terminal":        "Terminal öffnen",
		"action.group.ssh":             "SSH/SFTP-Zugriff verwalten",
		"action.group.users":           "Benutzer und Rechte verwalten",
		"action.group.password":        "Kontopasswort ändern",
		"action.group.security":        "Sicherheitseinstellungen ändern",
		"action.group.services":        "Dienste verwalten",
		"action.group.update":          "Mini Panel aktualisieren",
		"action.group.uninstall":       "Mini Panel deinstallieren",
	} {
		de[k] = v
	}
}
