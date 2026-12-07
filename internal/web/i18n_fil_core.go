package web

// English text of the shell of every page: the name, the navigation, the sign-in form and the errors of the first-run page.
func init() {
	for k, v := range map[string]string{
		"app.name":         "Mini Panel",
		"theme.toggle":     "Palitan ang light/dark na tema",
		"nav.main":         "Pangunahing nabigasyon",
		"nav.skip":         "Lumaktaw sa nilalaman",
		"login.title":      "Mag-sign in",
		"login.wrong":      "Maling username o password.",
		"login.locked":     "Masyadong maraming bigong pagsubok. Subukan muli sa loob ng %d segundo.",
		"page.login":       "Mag-sign in",
		"page.setup":       "I-set up ang Mini Panel",
		"page.notfound":    "Hindi nahanap ang page",
		"setup.err.user":   "Di-wastong username. Gumamit ng maliliit na titik, numero, gitling, o underscore, at magsimula sa titik.",
		"setup.err.short":  "Dapat may hindi bababa sa %d karakter ang password.",
		"setup.err.long":   "Masyadong mahaba ang password (maximum na 256 karakter).",
		"setup.err.match":  "Hindi magkatugma ang mga password.",
		"setup.err.hash":   "Hindi ma-hash ang password. Pakisubukan muli.",
		"setup.err.nosave": "Hindi ma-save ang account: hindi pa naka-configure ang account storage.",
		"setup.err.write":  "Hindi ma-save ang account: %s",
	} {
		fil[k] = v
	}
}
