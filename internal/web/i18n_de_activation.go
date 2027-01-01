package web

func init() {
	for k, v := range map[string]string{
		"page.activation":         "Mini Panel aktivieren",
		"activation.description":  "Verknüpfen Sie diesen VPS mit Ihrem Mini Panel Community-Konto.",
		"activation.active":       "Aktiviert",
		"activation.servers":      "Meine Server",
		"activation.instructions": "Kopieren Sie den Code, bestätigen Sie ihn im Community-Konto und prüfen Sie dann die Aktivierung.",
		"activation.link":         "Community-Aktivierung öffnen",
		"activation.poll":         "Aktivierung prüfen",
		"activation.privacy":      "Nur das Betriebssystem und eine geschützte Server-IP-Kennung werden verwendet. Lokale Passwörter und Website-Daten werden nicht gesendet.",
		"activation.begin":        "Kostenlose Aktivierung starten",
		"activation.unavailable":  "Aktivierung vorübergehend nicht verfügbar. Bitte erneut versuchen.",
		"activation.expired":      "Der Aktivierungscode ist abgelaufen. Starten Sie erneut.",
	} {
		de[k] = v
	}
}
