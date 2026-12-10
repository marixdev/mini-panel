package web

func init() {
	for k, v := range map[string]string{
		"page.dashboard":        "Übersicht",
		"ui.operations":         "Betrieb",
		"ui.protection":         "Schutz",
		"ui.observability":      "Überwachung",
		"ui.system":             "System",
		"ui.keys":               "Tastenkürzel",
		"ui.keys.single":        "Einzeltasten-Kürzel aktivieren",
		"ui.search":             "Schnellsuche",
		"ui.search.placeholder": "Seite oder Website suchen…",
		"ui.search.empty":       "Keine passenden Ergebnisse.",
		"ui.close":              "Schließen",
		"ui.open.source":        "Open-Source-Verwaltungsoberfläche",
		"ui.recent":             "Letzte Aktivitäten",
		"ui.server":             "Serverinformationen",
		"ui.os":                 "Betriebssystem",
		"ui.view.all":           "Alle anzeigen",
	} {
		de[k] = v
	}
}
