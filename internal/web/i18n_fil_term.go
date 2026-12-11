package web

// English text of the terminal.
func init() {
	for k, v := range map[string]string{
		"tab.terminal":              "Terminal",
		"term.hint":                 "Naka-sign in bilang account ng website. Hindi iniimbak ng panel ang tina-type o nakikita mo rito.",
		"term.connecting":           "Kumokonekta…",
		"term.connected":            "Nakakonekta",
		"term.closed":               "Natapos na ang session",
		"term.failed":               "Nabigo ang koneksyon",
		"term.off":                  "I-enable muna ang SSH/SFTP access para sa website na ito sa tab na",
		"term.loginfail":            "Hindi makapag-sign in bilang account ng website. Tingnan ang panel key sa tab na SSH/SFTP.",
		"term.toomany":              "Masyadong maraming terminal ang bukas. Magsara ng ilan at subukang muli.",
		"term.snippets":             "Mga naka-save na command",
		"term.snippets.hint":        "Naka-save sa browser na ito para sa website at Panel account na ito. Ilagay sa shell prompt, suriin, at pindutin ang Enter.",
		"term.snippets.insert":      "Ilagay sa terminal",
		"term.snippets.invalid":     "Maglagay ng pangalan at isang linya ng command na walang control character.",
		"term.snippets.unavailable": "Hindi mabasa o ma-save ang mga command sa browser na ito.",
	} {
		fil[k] = v
	}
}
