package web

// English text of the service ports card on the firewall page.
func init() {
	for k, v := range map[string]string{
		"port.title":           "Dienst-Ports",
		"port.sub":             "Verschieben Sie SSH, das Panel, phpMyAdmin oder Webmail auf einen anderen Port. Firewall und fail2ban passen sich der Änderung an.",
		"port.col.svc":         "Dienst",
		"port.col.now":         "Aktueller Port",
		"port.col.new":         "Neuer Port",
		"port.svc.ssh":         "SSH",
		"port.svc.panel":       "Panel",
		"port.svc.pma":         "phpMyAdmin",
		"port.svc.webmail":     "Webmail",
		"port.none":            "Nicht installiert",
		"port.pma.none":        "Installieren Sie zuerst phpMyAdmin auf der Seite „Dienste“.",
		"port.webmail.none":    "Verfügbar, sobald das Panel installiert ist.",
		"port.webmail.off":     "(wird verwendet, wenn Webmail aktiviert ist)",
		"port.busy":            "Schließen Sie zuerst die obige Änderung ab.",
		"port.change":          "Ändern",
		"port.cancel":          "Abbrechen, alten Port beibehalten",
		"port.open":            "Panel auf Port %d öffnen",
		"port.wait.ssh":        "SSH lauscht jetzt auf %s und auf %s.",
		"port.wait.ssh.d":      "Öffnen Sie eine neue SSH-Sitzung auf Port %s. Wenn sie funktioniert, schließen Sie den alten Port. Offene Sitzungen bleiben bestehen. Wenn nichts geschieht, wird nach 10 Minuten nur der alte Port wiederhergestellt.",
		"port.finish.ssh":      "Es funktioniert, %s schließen",
		"port.wait.panel":      "Das Panel antwortet jetzt auf Port %d und auf %d.",
		"port.wait.panel.go":   "Öffnen Sie das Panel auf dem neuen Port und schließen Sie die Änderung dort ab. Der Browser warnt erneut vor dem Zertifikat, wenn es selbstsigniert ist. Wenn nichts geschieht, wird nach 10 Minuten nur der alte Port wiederhergestellt.",
		"port.wait.panel.here": "Sie haben diese Seite auf dem neuen Port geöffnet, also funktioniert er. Schließen Sie den alten Port, um die Änderung abzuschließen.",
		"port.finish.panel":    "Port %d schließen",
		"port.hint.two":        "SSH und das Panel werden in zwei Schritten geändert: Der neue Port wird neben dem alten geöffnet, und der alte wird erst geschlossen, nachdem Sie bestätigt haben, dass der neue funktioniert.",
		"port.hint.provider":   "Wenn Ihr Anbieter eine eigene Firewall hat (Security Group), öffnen Sie den neuen Port zuerst dort. Das Panel kann sie nicht ändern.",
		"port.hint.detect":     "Der SSH-Port wird von sshd erkannt, auch wenn der Anbieter einen anderen Port als 22 festgelegt hat. Terminal und Dateimanager verwenden immer den erkannten Port.",
		"port.fail":            "Port nicht geändert",
		"port.err.bad":         "Ungültiger Port: %s.",
		"port.err.svc":         "Unbekannter Dienst.",
		"port.err.waiting":     "Eine andere Portänderung ist noch nicht abgeschlossen. Schließen Sie sie zuerst ab oder brechen Sie sie ab.",
		"act.port.set":         "Port von %s auf %d ändern",
		"act.port.finish":      "Portänderung von %s abschließen",
		"act.port.cancel":      "Portänderung von %s abbrechen",
	} {
		de[k] = v
	}
}
