package web

// English text of the certificate card of the security page: the certificate of the panel and of the database browser, which share one.
func init() {
	for k, v := range map[string]string{
		"psl.title":            "SSL certificate ng panel",
		"psl.sub":              "Iisang certificate ang ginagamit ng panel at phpMyAdmin, kaya nawawala ang mga babala ng browser sa dalawang port kapag binuksan gamit ang domain.",
		"psl.mode.selfsigned":  "Self-signed",
		"psl.mode.letsencrypt": "Let's Encrypt",
		"psl.mode.custom":      "Custom na certificate",
		"psl.selfsigned.d":     "Self-signed na certificate ang gamit ng panel, kaya may mga babala ang browser. Ituro ang isang domain sa server na ito at mag-issue ng certificate sa ibaba.",
		"psl.domain":           "Domain",
		"psl.urls":             "Mga address ng access",
		"psl.panel":            "Panel",
		"psl.pma":              "phpMyAdmin",
		"psl.notcover":         "Hindi saklaw ng kasalukuyang certificate ang domain na ito.",
		"psl.auto":             "Let's Encrypt, awtomatikong nire-renew 30 araw bago ang expiration gamit ang renewal timer ng website.",
		"psl.manual":           "Hindi awtomatikong nire-renew ang mga custom na certificate. Palitan bago ang expiration.",
		"psl.le.title":         "Mag-issue gamit ang Let's Encrypt",
		"psl.le.desc":          "Libre. Sinusuri ng panel ang DNS, nagbubukas ng nginx server block sa port 80 para sa verification, at ini-install ang certificate para sa dalawang port.",
		"psl.le.btn":           "Mag-issue ng certificate",
		"psl.le.replace":       "I-reissue",
		"psl.le.hint":          "Ituro ang A record ng domain sa %s at buksan ang port 80 sa Internet, kabilang sa firewall ng provider mo. Gumamit ng hiwalay na domain para sa panel.",
		"psl.own.title":        "Gumamit ng custom na certificate",
		"psl.own.desc":         "I-paste ang certificate na binili o inisyu ng iba na sumasaklaw sa domain sa itaas.",
		"psl.own.btn":          "I-install ang certificate",
		"psl.relogin":          "Pagkatapos magpalit, buksan ang panel gamit ang bagong domain at mag-sign in muli. Nakatali ang mga session sa orihinal nilang address.",
		"psl.off.title":        "Bumalik sa self-signed na certificate",
		"psl.off.warn":         "Titigil ang pagtugon ng panel sa domain na ito. Mananatiling available ang access sa pamamagitan ng IP gamit ang self-signed na certificate.",
		"psl.off.btn":          "Gumamit ng self-signed na certificate",
		"psl.fail":             "Hindi nakumpleto ang aksyon",
		"psl.err.domain":       "Maglagay ng domain na naka-lowercase at may tuldok, hal. panel.example.com. Hindi sinusuportahan ang mga IP address.",
		"psl.err.nokey":        "I-paste ang private key ng certificate.",
		"psl.err.site":         "Ang domain na ito ay pag-aari ng isang website. Gumamit ng hiwalay na pangalan para sa panel, hal. panel.example.com.",
		"psl.err.dns":          "Hindi nakaturo ang domain sa server na ito. Suriin ang A record at subukang muli pagkalipas ng ilang minuto.",
		"act.psl.le":           "Mag-issue ng Let's Encrypt na certificate para sa panel",
		"act.psl.custom":       "Mag-install ng custom na certificate para sa panel",
		"act.psl.off":          "Ibalik ang self-signed na certificate ng panel",
	} {
		fil[k] = v
	}
}
