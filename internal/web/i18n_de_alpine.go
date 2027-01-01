package web

func init() {
	for k, v := range map[string]string{
		"alpine.site.local":          "Website-HTTP ist nur von diesem Server aus erreichbar (Loopback).",
		"alpine.ssh.local":           "SSH/SFTP ist nur von diesem Server aus erreichbar. Verwenden Sie für den Fernzugriff den Dateimanager oder das Terminal im Panel.",
		"alpine.backup.note":         "Tägliche lokale Backups sind ab 512 MiB RAM verfügbar; kleinere Profile nutzen manuelle Backups. Die Wiederherstellung überschreibt archivierte Dateien und Tabellen, behält aber andere neuere Dateien.",
		"alpine.ssl.local":           "Nur benutzerdefinierte Zertifikate sind verfügbar. HTTPS ist nur von diesem Server aus erreichbar; automatische Ausstellung und Verlängerung sind nicht verfügbar.",
		"alpine.website.unsupported": "Der gewählte Website-Typ, die PHP-Version oder die Anwendung wird nicht unterstützt. PHP-Anwendungen benötigen unter Alpine natives PHP 8.3–8.5.",
		"alpine.webmail.local":       "Webmail ist nur über die Loopback-Schnittstelle erreichbar. Verwenden Sie einen SSH-Tunnel oder aktivieren Sie den öffentlichen Zugriff ausdrücklich.",
		"alpine.webmail.public":      "Webmail-Fernzugriff erlauben (HTTPS-Port; Host- und Anbieter-Firewall müssen ihn erlauben)",
		"alpine.runtime.title":       "Anwendungslaufzeiten",
	} {
		de[k] = v
	}
}
