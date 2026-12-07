package web

// English text of the vHost tab.
func init() {
	for k, v := range map[string]string{
		"tab.vhost":        "vHost",
		"vh.title":         "nginx-Konfiguration der Website",
		"vh.sub":           "Bearbeiten Sie den nginx-Server-Block dieser Website direkt. Das Panel führt nginx -t aus, bevor er geladen wird.",
		"vh.custom.badge":  "Benutzerdefinierte Konfiguration",
		"vh.default.badge": "Vom Panel erzeugt",
		"vh.custom.warn":   "Diese Website verwendet Ihre benutzerdefinierte Konfiguration. Änderungen an Domain, SSL und Weiterleitungen werden abgelehnt, bis Sie die Standardkonfiguration wiederherstellen. Die Let's-Encrypt-Erneuerung funktioniert weiterhin.",
		"vh.default.hint":  "Das Panel erzeugt diese Konfiguration aus Domain, SSL und Einstellungen der Website. Wenn Sie Änderungen speichern, wechselt die Website zu Ihrer benutzerdefinierten Version.",
		"vh.text":          "Konfiguration",
		"vh.hint":          "Maximal %d KB. Wenn nginx -t fehlschlägt, bleibt die laufende Konfiguration erhalten.",
		"vh.hint.ssl":      "SSL ist aktiviert: Behalten Sie location /.well-known/acme-challenge/ bei, damit Let's Encrypt das Zertifikat erneuern kann.",
		"vh.save":          "Speichern und anwenden",
		"vh.reset.title":   "Standardkonfiguration wiederherstellen",
		"vh.reset.warn":    "Ihre benutzerdefinierte Konfiguration wird verworfen und aus den aktuellen Einstellungen neu erzeugt. Kopieren Sie Ihre Änderungen vorher an einen anderen Ort.",
		"vh.reset.btn":     "Standard wiederherstellen",
		"act.vhost.save":   "nginx-Konfiguration für Website %s speichern",
		"act.vhost.reset":  "nginx-Konfiguration für Website %s zurücksetzen",
		"vh.fail":          "Konfiguration nicht gespeichert",
		"vh.err.check":     "Ungültige Konfiguration: %s.",
		"vh.err.nginx":     "Anwenden nicht möglich. Die laufende Konfiguration wurde beibehalten; siehe nginx-Fehler unten.",
		"vh.err.custom":    "Dieser Vorgang ist nicht verfügbar, solange die Website eine benutzerdefinierte nginx-Konfiguration verwendet. Stellen Sie zuerst im Tab vHost die Standardkonfiguration wieder her.",
	} {
		de[k] = v
	}
}
