package web

// English text of the certificate card of the security page: the certificate of the panel and of the database browser, which share one.
func init() {
	for k, v := range map[string]string{
		"psl.title":            "SSL-Zertifikat des Panels",
		"psl.sub":              "Das Panel und phpMyAdmin verwenden ein gemeinsames Zertifikat. Dadurch entfallen Browserwarnungen auf beiden Ports beim Zugriff über die Domain.",
		"psl.mode.selfsigned":  "Selbstsigniert",
		"psl.mode.letsencrypt": "Let's Encrypt",
		"psl.mode.custom":      "Eigenes Zertifikat",
		"psl.selfsigned.d":     "Das Panel verwendet ein selbstsigniertes Zertifikat, was Browserwarnungen verursacht. Richten Sie eine Domain auf diesen Server und stellen Sie unten ein Zertifikat aus.",
		"psl.domain":           "Domain",
		"psl.urls":             "Zugriffsadressen",
		"psl.panel":            "Panel",
		"psl.pma":              "phpMyAdmin",
		"psl.notcover":         "Das aktuelle Zertifikat deckt diese Domain nicht ab.",
		"psl.auto":             "Let's Encrypt, wird 30 Tage vor Ablauf über den Verlängerungs-Timer der Websites automatisch erneuert.",
		"psl.manual":           "Eigene Zertifikate werden nicht automatisch erneuert. Ersetzen Sie sie vor Ablauf.",
		"psl.le.title":         "Mit Let's Encrypt ausstellen",
		"psl.le.desc":          "Kostenlos. Das Panel prüft das DNS, öffnet zur Verifizierung einen nginx-Server-Block auf Port 80 und installiert das Zertifikat für beide Ports.",
		"psl.le.btn":           "Zertifikat ausstellen",
		"psl.le.replace":       "Neu ausstellen",
		"psl.le.hint":          "Richten Sie den A-Record der Domain auf %s und öffnen Sie Port 80 zum Internet, auch in der Firewall Ihres Anbieters. Verwenden Sie für das Panel eine eigene Domain.",
		"psl.own.title":        "Eigenes Zertifikat verwenden",
		"psl.own.desc":         "Fügen Sie ein gekauftes oder extern ausgestelltes Zertifikat ein, das die obige Domain abdeckt.",
		"psl.own.btn":          "Zertifikat installieren",
		"psl.relogin":          "Öffnen Sie das Panel nach der Änderung über die neue Domain und melden Sie sich erneut an. Sitzungen sind an ihre ursprüngliche Adresse gebunden.",
		"psl.off.title":        "Zum selbstsignierten Zertifikat zurückkehren",
		"psl.off.warn":         "Das Panel antwortet auf dieser Domain nicht mehr. Der Zugriff bleibt per IP-Adresse mit einem selbstsignierten Zertifikat möglich.",
		"psl.off.btn":          "Selbstsigniertes Zertifikat verwenden",
		"psl.fail":             "Aktion nicht abgeschlossen",
		"psl.err.domain":       "Geben Sie eine Domain in Kleinbuchstaben mit einem Punkt ein, z. B. panel.example.com. IP-Adressen werden nicht unterstützt.",
		"psl.err.nokey":        "Fügen Sie den privaten Schlüssel des Zertifikats ein.",
		"psl.err.site":         "Diese Domain gehört zu einer Website. Verwenden Sie für das Panel einen eigenen Namen, z. B. panel.example.com.",
		"psl.err.dns":          "Die Domain verweist nicht auf diesen Server. Prüfen Sie den A-Eintrag und versuchen Sie es in einigen Minuten erneut.",
		"act.psl.le":           "Let's-Encrypt-Zertifikat für das Panel ausstellen",
		"act.psl.custom":       "Eigenes Zertifikat für das Panel installieren",
		"act.psl.off":          "Selbstsigniertes Zertifikat des Panels wiederherstellen",
	} {
		de[k] = v
	}
}
