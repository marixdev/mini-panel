package web

// English text of the site list button and the cards at the end of the Overview tab.
func init() {
	for k, v := range map[string]string{
		"sites.manage": "Pamahalaan",
		"ov.del.title": "Burahin ang website",
		"ov.del.d":     "Permanenteng buburahin ang mga file, database, system account at configuration ng website na ito. Hindi na ito maibabalik.",
		"ov.del.btn":   "Burahin ang website",
		"ps.title":     "Pagpapabilis ng website",
		"ps.sub":       "Awtomatikong i-minify ang HTML, CSS at JS at i-optimize ang mga larawan sa server para sa mas mabilis na mga pahina nang hindi binabago ang iyong code.",
		"ps.on":        "Naka-enable",
		"ps.off":       "Naka-disable",
		"ps.gzip":      "I-minify at i-compress ang HTML, CSS at JS bago ipadala sa browser",
		"ps.cache":     "I-optimize at i-convert ang mga larawan (PNG→JPEG/WebP) para paliitin ang laki",
		"ps.btn.on":    "I-enable ang pagpapabilis",
		"ps.btn.off":   "I-disable ang pagpapabilis",
		"ps.note":      "Naka-cache ang mga na-optimize na file. Maaaring mas mabagal ang unang request; mas mabilis ang mga susunod.",
		"ps.custom":    "Gumagamit ang website na ito ng custom na nginx configuration sa tab na vHost. Idagdag doon ang mga pagespeed directive o ibalik ang default na configuration.",
		"act.speed":    "Baguhin ang mga setting ng pagpapabilis para sa website na %s",
	} {
		fil[k] = v
	}
}
