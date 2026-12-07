package web

// English text of the Logs tab of a website.
func init() {
	for k, v := range map[string]string{
		"tab.logs":        "Logs",
		"log.title":       "Website-Logs",
		"log.sub":         "Neueste Logzeilen, die neuesten unten. Nur lesbar.",
		"log.kinds":       "Log-Typ",
		"log.kind.access": "Zugriff",
		"log.kind.error":  "Fehler",
		"log.kind.app":    "Anwendung",
		"log.search":      "Nur Zeilen anzeigen, die Folgendes enthalten",
		"log.search.ph":   "z. B. 404, eine IP-Adresse oder ein Pfad",
		"log.lines":       "Zeilen",
		"log.show":        "Anzeigen",
		"log.size":        "Gesamtgröße der Datei",
		"log.matched":     "Passende Zeilen",
		"log.truncated":   "Große Datei: Es wird nur das Ende durchsucht",
		"log.view":        "Log-Inhalt",
		"log.missing":     "Noch kein Log unter %s. Es wird erstellt, sobald die Website die erste Anfrage erhält.",
		"log.empty":       "Das Log ist leer.",
		"log.nomatch":     "Keine passenden Zeilen am Ende dieses Logs.",
		"log.hint":        "Zugriffslogs protokollieren Anfragen, Fehlerlogs protokollieren nginx-Fehler. Logs von Node- und Python-Anwendungen stammen vom Website-Dienst. Logs werden täglich rotiert und 14 Kopien aufbewahrt.",
		"log.err.query":   "Ungültiger Suchtext; der Filter wurde nicht angewendet.",
	} {
		de[k] = v
	}
}
