package web

func init() {
	for k, v := range map[string]string{
		"kind.go":           "Go / Linux binary",
		"new.desc.go":       "Magpatakbo ng na-compile na Go o ibang Linux HTTP app bilang serbisyo ng website.",
		"new.go.entry":      "Path ng executable sa loob ng root ng website. Nakikinig ang app sa 127.0.0.1 sa port na nasa environment variable na PORT.",
		"go.run.hint":       "I-upload ang executable gamit ang File Manager, bigyan ng pahintulot na patakbuhin ito ang account ng website, at ilapat ang mga setting.",
		"page.benix":        "Benix",
		"benix.intro":       "I-install ang Benix %s mula sa GitHub. Iisang domain ang gamit ng website at API.",
		"benix.deploy":      "I-deploy ang Benix",
		"benix.apply":       "Ilapat at i-restart",
		"benix.empty":       "Wala pang naka-configure na website ng Benix.",
		"benix.dns":         "Ituro ang domain sa server na ito at mag-issue ng sertipiko sa tab na SSL ng website.",
		"benix.benchmark":   "Pagsubok sa VPS",
		"benix.local":       "Sukatin ang CPU, memory at disk ng VPS na ito. Mananatili ang resulta sa session na ito nang 30 minuto maliban kung ilathala mo ito.",
		"benix.running":     "Tumatakbo ang benchmark. Awtomatikong magre-refresh ang pahina.",
		"benix.disk":        "Performance ng disk",
		"benix.average":     "Average",
		"benix.round":       "Takbo %d",
		"benix.seq.write":   "Sunud-sunod na pagsulat",
		"benix.seq.read":    "Sunud-sunod na pagbasa",
		"benix.latency":     "Latency",
		"benix.block":       "Laki ng block",
		"benix.read.iops":   "IOPS sa pagbasa",
		"benix.write.iops":  "IOPS sa pagsulat",
		"benix.read.bw":     "Bandwidth sa pagbasa",
		"benix.write.bw":    "Bandwidth sa pagsulat",
		"benix.network":     "Bilis ng network",
		"benix.endpoint":    "Test server",
		"benix.download":    "Download",
		"benix.upload":      "Upload",
		"benix.run":         "Patakbuhin ang pagsubok",
		"benix.metric":      "Sukatan",
		"benix.value":       "Resulta",
		"benix.public":      "Tingnan ang pampublikong ulat",
		"benix.publish":     "Ilathala ang resulta",
		"benix.needs.https": "I-deploy ang Benix at i-enable ang HTTPS para mailathala ang resulta.",
		"benix.expired":     "Nag-expire na, napalitan na, o kasalukuyang inilalathala ang resulta.",
	} {
		fil[k] = v
	}
}
