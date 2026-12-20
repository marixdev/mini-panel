package web

func init() {
	for k, v := range map[string]string{
		"kind.change":      "Baguhin ang uri ng website",
		"kind.target":      "Bagong uri ng website",
		"kind.configure":   "I-configure",
		"kind.change.hint": "Ihanda muna ang mga file ng app. Hihinto muna ang awtomatikong pag-deploy kapag lumipat mula sa Static.",
		"kind.change.port": "Iwang blangko para sa default na socket o awtomatikong port.",

		"kind.go":      "Go / Linux binary",
		"new.desc.go":  "Magpatakbo ng na-compile na Go o ibang Linux HTTP app bilang serbisyo ng website.",
		"new.go.entry": "Path ng executable sa loob ng root ng website. Nakikinig ang app sa 127.0.0.1 sa port na nasa environment variable na PORT.",
		"go.run.hint":  "I-upload ang executable gamit ang File Manager, bigyan ng pahintulot na patakbuhin ito ang account ng website, at ilapat ang mga setting.",
	} {
		fil[k] = v
	}
}
