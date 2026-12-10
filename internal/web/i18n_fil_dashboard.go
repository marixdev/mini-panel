package web

func init() {
	for k, v := range map[string]string{
		"page.dashboard":        "Pangkalahatang-ideya",
		"ui.operations":         "Mga operasyon",
		"ui.protection":         "Proteksyon",
		"ui.observability":      "Pagsubaybay",
		"ui.system":             "Sistema",
		"ui.keys":               "Mga keyboard shortcut",
		"ui.keys.single":        "I-enable ang mga shortcut na iisang key",
		"ui.search":             "Mabilis na paghahanap",
		"ui.search.placeholder": "Maghanap ng pahina o website…",
		"ui.search.empty":       "Walang tugmang resulta.",
		"ui.close":              "Isara",
		"ui.open.source":        "Open-source na control panel",
		"ui.recent":             "Kamakailang aktibidad",
		"ui.server":             "Impormasyon ng server",
		"ui.os":                 "Operating system",
		"ui.view.all":           "Tingnan lahat",
	} {
		fil[k] = v
	}
}
