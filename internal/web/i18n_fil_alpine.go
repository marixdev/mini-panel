package web

func init() {
	for k, v := range map[string]string{
		"alpine.site.local":          "Ang HTTP ng website ay maa-access lamang mula sa server na ito (loopback).",
		"alpine.ssh.local":           "Ang SSH/SFTP ay maa-access lamang mula sa server na ito. Para sa malayuang pag-access sa file, gamitin ang File Manager o Terminal sa panel.",
		"alpine.backup.note":         "Available ang araw-araw na lokal na backup sa mga profile na may 512 MiB RAM pataas; manu-manong backup ang ginagamit sa mas maliit na profile. Pinapalitan ng restore ang mga naka-archive na file at table, ngunit pinapanatili ang mga hindi kaugnay na bagong file.",
		"alpine.ssl.local":           "Mga custom na certificate lamang ang available. Ang HTTPS ay maa-access lamang mula sa server na ito; hindi available ang awtomatikong pag-isyu at pag-renew.",
		"alpine.website.unsupported": "Hindi suportado ang napiling uri ng website, bersyon ng PHP o application. Kailangan ng mga PHP application sa Alpine ang native PHP 8.3–8.5.",
		"alpine.webmail.local":       "Sa lokal na loopback lamang nakikinig ang Webmail. Gumamit ng SSH tunnel o i-off ito at muling i-enable na may pampublikong access.",
		"alpine.webmail.public":      "Payagan ang malayuang access sa Webmail (HTTPS port; kailangang payagan sa firewall ng server at provider)",
		"alpine.runtime.title":       "Mga runtime ng application",
	} {
		fil[k] = v
	}
}
