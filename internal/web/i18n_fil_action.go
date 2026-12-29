package web

func init() {
	for k, v := range map[string]string{
		"action.group.site_extensions": "Baguhin ang mga extension ng PHP",
		"page.action2fa":               "Kumpirmahin ang aksyon",
		"action.title":                 "Proteksyon ng aksyon",
		"action.scope":                 "Saklaw ng proteksyon",
		"action.login":                 "Pag-sign in lamang",
		"action.advanced":              "Pag-sign in at mga napiling aksyon",
		"action.choose":                "Mga protektadong aksyon",
		"action.scopehint":             "Piliin ang mga aksyong nangangailangan ng bagong code. Umiiral pa rin ang mga pahintulot.",
		"action.fresh":                 "Gumamit ng bagong code. Hindi maaaring muling gamitin ang nagamit na code.",
		"action.save":                  "I-save ang proteksyon",
		"action.saved":                 "Nai-save ang proteksyon",
		"action.invalid":               "Pumili ng wastong saklaw at kahit isang aksyon.",
		"action.expired":               "Nag-expire o hindi wasto ang kumpirmasyon. Simulan muli ang aksyon.",
		"action.locked":                "Masyadong maraming pagtatangka o nakabinbing aksyon. Subukan muli mamaya.",
		"action.wrong":                 "Hindi wasto o nagamit na ang code. Hintayin ang susunod na code.",
		"action.confirmhint":           "Suriin ang aksyon bago ilagay ang code. Mag-e-expire ang kumpirmasyon sa dalawang minuto.",
		"action.confirm":               "Beripikahin at magpatuloy",
		"action.group.site_create":     "Gumawa ng website",
		"action.group.site_delete":     "Mag-delete ng website",
		"action.group.site_kind":       "Baguhin ang uri ng website",
		"action.group.db_delete":       "Mag-delete ng database",
		"action.group.db_password":     "Baguhin ang password ng database",
		"action.group.backup_restore":  "I-restore ang backup",
		"action.group.vhost":           "I-edit ang Nginx configuration",
		"action.group.terminal":        "Buksan ang Terminal",
		"action.group.ssh":             "Pamahalaan ang SSH/SFTP access",
		"action.group.users":           "Pamahalaan ang account at mga pahintulot",
		"action.group.password":        "Baguhin ang password ng account",
		"action.group.security":        "Baguhin ang setting ng seguridad",
		"action.group.services":        "Pamahalaan ang mga serbisyo",
		"action.group.update":          "I-update ang Mini Panel",
		"action.group.uninstall":       "I-uninstall ang Mini Panel",
	} {
		fil[k] = v
	}
}
