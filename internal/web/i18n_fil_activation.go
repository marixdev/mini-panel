package web

func init() {
	for k, v := range map[string]string{
		"page.activation":         "I-activate ang Mini Panel",
		"activation.description":  "Iugnay ang VPS na ito sa iyong Mini Panel Community account.",
		"activation.active":       "Aktibo",
		"activation.servers":      "Mga server ko",
		"activation.instructions": "Kopyahin ang code, kumpirmahin sa Community account, at suriin ang activation.",
		"activation.link":         "Buksan ang Community activation",
		"activation.poll":         "Suriin ang activation",
		"activation.privacy":      "Operating system at protektadong server IP identifier lamang ang ginagamit. Walang lokal na password o datos ng website na ipinapadala.",
		"activation.begin":        "Simulan ang libreng activation",
		"activation.unavailable":  "Pansamantalang hindi available ang activation. Subukan muli.",
		"activation.expired":      "Nag-expire ang activation code. Magsimula muli.",
	} {
		fil[k] = v
	}
}
