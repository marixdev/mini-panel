package web

func init() {
	for k, v := range map[string]string{
		"kind.go":           "Go / Linux-Binärdatei",
		"new.desc.go":       "Eine kompilierte Go- oder andere Linux-HTTP-Anwendung als Website-Dienst ausführen.",
		"new.go.entry":      "Pfad zur ausführbaren Datei relativ zum Website-Verzeichnis. Die Anwendung lauscht auf 127.0.0.1 am Port aus der Umgebungsvariablen PORT.",
		"go.run.hint":       "Die ausführbare Datei im Dateimanager hochladen, dem Website-Konto Ausführungsrechte geben und die Website-Konfiguration anwenden.",
		"page.benix":        "Benix",
		"benix.intro":       "Benix %s von GitHub installieren. Website und API verwenden dieselbe Domain.",
		"benix.deploy":      "Benix bereitstellen",
		"benix.apply":       "Anwenden und neu starten",
		"benix.empty":       "Es ist keine Benix-Website eingerichtet.",
		"benix.dns":         "Die Domain auf diesen Server zeigen lassen und im SSL-Tab der Website ein Zertifikat ausstellen.",
		"benix.benchmark":   "VPS-Benchmark",
		"benix.local":       "CPU, Arbeitsspeicher und Datenträger dieses VPS messen. Ohne Veröffentlichung bleibt das Ergebnis 30 Minuten in dieser Sitzung.",
		"benix.running":     "Benchmark läuft. Die Seite aktualisiert sich automatisch.",
		"benix.disk":        "Datenträgerleistung",
		"benix.average":     "Durchschnitt",
		"benix.round":       "Lauf %d",
		"benix.seq.write":   "Sequenzielles Schreiben",
		"benix.seq.read":    "Sequenzielles Lesen",
		"benix.latency":     "Latenz",
		"benix.block":       "Blockgröße",
		"benix.read.iops":   "Lese-IOPS",
		"benix.write.iops":  "Schreib-IOPS",
		"benix.read.bw":     "Lesedurchsatz",
		"benix.write.bw":    "Schreibdurchsatz",
		"benix.network":     "Netzwerkgeschwindigkeit",
		"benix.endpoint":    "Messserver",
		"benix.download":    "Download",
		"benix.upload":      "Upload",
		"benix.run":         "Benchmark starten",
		"benix.metric":      "Messwert",
		"benix.value":       "Ergebnis",
		"benix.public":      "Öffentlichen Bericht anzeigen",
		"benix.publish":     "Ergebnis veröffentlichen",
		"benix.needs.https": "Zum Veröffentlichen Benix bereitstellen und HTTPS aktivieren.",
		"benix.expired":     "Das Ergebnis ist abgelaufen, wurde ersetzt oder wird bereits veröffentlicht.",
	} {
		de[k] = v
	}
}
