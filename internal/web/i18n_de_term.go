package web

// English text of the terminal.
func init() {
	for k, v := range map[string]string{
		"tab.terminal":    "Terminal",
		"term.hint":       "Angemeldet als Website-Konto. Das Panel speichert nicht, was Sie hier eingeben oder sehen.",
		"term.connecting": "Verbindung wird hergestellt…",
		"term.connected":  "Verbunden",
		"term.closed":     "Sitzung beendet",
		"term.failed":     "Verbindung fehlgeschlagen",
		"term.off":        "Aktivieren Sie zuerst den SSH/SFTP-Zugang für diese Website im Tab",
		"term.loginfail":  "Anmeldung als Website-Konto nicht möglich. Prüfen Sie den Panel-Schlüssel im Tab „SSH/SFTP“.",
		"term.toomany":    "Zu viele Terminals geöffnet. Schließen Sie einige und versuchen Sie es erneut.",
	} {
		de[k] = v
	}
}
