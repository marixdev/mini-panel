package web

func init() {
	for k, v := range map[string]string{
		"kind.go":      "Go / Linux-Binärdatei",
		"new.desc.go":  "Eine kompilierte Go- oder andere Linux-HTTP-Anwendung als Website-Dienst ausführen.",
		"new.go.entry": "Pfad zur ausführbaren Datei relativ zum Website-Verzeichnis. Die Anwendung lauscht auf 127.0.0.1 am Port aus der Umgebungsvariablen PORT.",
		"go.run.hint":  "Die ausführbare Datei im Dateimanager hochladen, dem Website-Konto Ausführungsrechte geben und die Website-Konfiguration anwenden.",
		"page.benix":   "Benix",
		"benix.intro":  "Benix %s von GitHub installieren. Website und API verwenden dieselbe Domain.",
		"benix.deploy": "Benix bereitstellen",
		"benix.apply":  "Anwenden und neu starten",
		"benix.empty":  "Es ist keine Benix-Website eingerichtet.",
		"benix.dns":    "Die Domain auf diesen Server zeigen lassen und im SSL-Tab der Website ein Zertifikat ausstellen.",
	} {
		de[k] = v
	}
}
