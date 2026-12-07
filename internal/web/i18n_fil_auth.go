package web

// English text of the sign-in, first-run and not-found pages.
func init() {
	for k, v := range map[string]string{
		"notfound.description":     "Hindi umiiral ang address na ito o nagbago na ito. Suriin ang URL o bumalik sa home page.",
		"setup.description":        "Ito lang ang account na ginagamit sa pag-sign in sa Mini Panel. Piliin ang iyong username at password.",
		"setup.password.hint":      "Hindi bababa sa 12 character. Maaari kang gumamit ng passphrase.",
		"login.code.hint":          "Ilagay ang 6-digit na code mula sa iyong authenticator app.",
		"login.description":        "Gamitin ang iyong administrator account para magpatuloy.",
		"notfound.document.title":  "Hindi nahanap ang pahina - Mini Panel",
		"setup.username.hint":      "maliliit na letra, numero at gitling lang",
		"setup.submit":             "Gumawa ng account at mag-sign in",
		"notfound.heading":         "Hindi nahanap ang pahinang ito",
		"login.document.title":     "Mag-sign in - Mini Panel",
		"setup.heading":            "Gawin ang iyong account.",
		"foot.cpu":                 "%s CPU",
		"foot.ram":                 "%s RAM",
		"login.heading":            "Mag-sign in sa iyong panel.",
		"setup.document.title":     "I-set up ang Mini Panel",
		"notfound.back":            "Bumalik",
		"setup.badge":              "UNANG SETUP",
		"login.code.heading":       "Ilagay ang iyong verification code.",
		"setup.password.confirm":   "Kumpirmahin ang password",
		"setup.locked":             "Buksan ang pahinang ito gamit ang setup link na ipinakita sa dulo ng installation. Kung wala ka na nito, mag-sign in sa server sa pamamagitan ng SSH at patakbuhin ang:",
		"setup.locked.hint":        "Gumagana lang ang link hanggang sa magawa ang unang account.",
		"notfound.home":            "Pumunta sa home page",
		"auth.username":            "Username",
		"auth.password.show.label": "Ipakita ang password",
		"auth.skip":                "Lumaktaw sa form",
		"auth.code":                "Verification code",
		"auth.signin":              "Mag-sign in",
		"auth.confirm":             "Kumpirmahin",
		"auth.password":            "Password",
		"auth.password.show":       "Ipakita",
		"auth.password.hide":       "Itago",
		"language.label":           "Wika",
	} {
		fil[k] = v
	}
}
