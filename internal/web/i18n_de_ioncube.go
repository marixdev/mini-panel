package web

func init() {
	for k, v := range map[string]string{
		"ioncube.unavailable":  "ionCube nicht verfügbar",
		"ioncube.selection":    "PHP bleibt ohne ionCube nutzbar. Wählen Sie bei Bedarf eine kompatible Version.",
		"ioncube.current":      "ionCube Loader ist für PHP %s nicht verfügbar.",
		"ioncube.php80":        "Kein kompatibler PHP-8.0-Loader enthalten.",
		"ioncube.alpinearm":    "Kein kompatibler Alpine-ARM64-Loader (musl) enthalten.",
		"ioncube.alpinelegacy": "Kein kompatibler Alpine-Loader für PHP 5.6 oder 7.0 enthalten.",
		"ioncube.elarm":        "Der ältere ARM64-Loader ist mit SELinux enforcing unter EL9/10 inkompatibel.",
		"ioncube.noloader":     "Der kompatible Loader fehlt oder hat die Laufzeitprüfung nicht bestanden.",
	} {
		de[k] = v
	}
}
