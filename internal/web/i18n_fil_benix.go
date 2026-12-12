package web

func init() {
	for k, v := range map[string]string{
		"kind.go":      "Go / Linux binary",
		"new.desc.go":  "Magpatakbo ng na-compile na Go o ibang Linux HTTP app bilang serbisyo ng website.",
		"new.go.entry": "Path ng executable sa loob ng root ng website. Nakikinig ang app sa 127.0.0.1 sa port na nasa environment variable na PORT.",
		"go.run.hint":  "I-upload ang executable gamit ang File Manager, bigyan ng pahintulot na patakbuhin ito ang account ng website, at ilapat ang mga setting.",
		"page.benix":   "Benix",
		"benix.intro":  "I-install ang Benix %s mula sa GitHub. Iisang domain ang gamit ng website at API.",
		"benix.deploy": "I-deploy ang Benix",
		"benix.apply":  "Ilapat at i-restart",
		"benix.empty":  "Wala pang naka-configure na website ng Benix.",
		"benix.dns":    "Ituro ang domain sa server na ito at mag-issue ng sertipiko sa tab na SSL ng website.",
	} {
		fil[k] = v
	}
}
