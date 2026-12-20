package web

func init() {
	for k, v := range map[string]string{
		"kind.change":      "Website-Typ ändern",
		"kind.target":      "Neuer Website-Typ",
		"kind.configure":   "Konfigurieren",
		"kind.change.hint": "Bereiten Sie zuerst die Anwendungsdateien vor. Der Wechsel von Statisch pausiert die automatische Bereitstellung.",
		"kind.change.port": "Leer lassen für den Standard-Socket oder einen automatisch zugewiesenen Port.",

		"kind.go":      "Go / Linux-Binärdatei",
		"new.desc.go":  "Eine kompilierte Go- oder andere Linux-HTTP-Anwendung als Website-Dienst ausführen.",
		"new.go.entry": "Pfad zur ausführbaren Datei relativ zum Website-Verzeichnis. Die Anwendung lauscht auf 127.0.0.1 am Port aus der Umgebungsvariablen PORT.",
		"go.run.hint":  "Die ausführbare Datei im Dateimanager hochladen, dem Website-Konto Ausführungsrechte geben und die Website-Konfiguration anwenden.",
	} {
		de[k] = v
	}
}
