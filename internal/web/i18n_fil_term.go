package web

// English text of the terminal.
func init() {
	for k, v := range map[string]string{
		"tab.terminal":              "Terminal",
		"term.hint":                 "Naka-sign in bilang account ng website.",
		"term.connecting":           "Kumokonekta…",
		"term.connected":            "Nakakonekta",
		"term.closed":               "Natapos na ang session",
		"term.failed":               "Nabigo ang koneksyon",
		"term.off":                  "I-enable muna ang SSH/SFTP access para sa website na ito sa tab na",
		"term.loginfail":            "Hindi makapag-sign in bilang account ng website. Tingnan ang panel key sa tab na SSH/SFTP.",
		"term.toomany":              "Masyadong maraming terminal ang bukas. Magsara ng ilan at subukang muli.",
		"term.snippets":             "Mga naka-save na command",
		"term.snippets.add":         "Bagong naka-save na command",
		"term.snippets.insert":      "Ilagay sa terminal",
		"term.snippets.invalid":     "Maglagay ng pangalan at isang linya ng command na walang control character.",
		"term.snippets.unavailable": "Hindi mabasa o ma-save ang mga command sa server.",
		"site.insights.hint":        "Sukatin ang website gamit ang Google Lighthouse.",
		"site.insights.open":        "Suriin ang performance",
		"site.insights.mobile":      "Mobile",
		"site.insights.desktop":     "Desktop",
		"site.insights.score":       "Performance score",

		"site.insights.error":       "Walang ibinalik na ulat ang Google.",
		"site.insights.quota":       "Naubos ang quota ng PageSpeed. Gumamit ng sariling API key o buksan ang Google.",
		"site.insights.key.error":   "Suriin ang API key at mga pahintulot sa Google Cloud.",
		"site.insights.audit.error": "Hindi natapos ng Lighthouse ang pagsukat.",
		"site.insights.google":      "Buksan ang PageSpeed Insights sa Google",
		"site.insights.key.set":     "Nai-save",
		"site.dns.hint":             "Ikonekta ang API token na may Zone Read at DNS Edit para sa mga zone na pamamahalaan.",
		"site.dns.error":            "Hindi nakumpleto ang kahilingan sa Cloudflare. Suriin ang token at rekord.",
		"page.cloudflare-dns":       "Cloudflare DNS",
		"site.dns.legacy":           "Gamitin ang kasalukuyang koneksyon ng website",
		"site.dns.open":             "Buksan ang zone",
		"site.dns.connect":          "Ikonekta ang Cloudflare",
		"site.dns.disconnect":       "Idiskonekta",
		"site.dns.add":              "Magdagdag ng DNS record",
		"site.dns.value":            "Halaga",
		"site.dns.priority":         "Priyoridad",
		"site.dns.confirm":          "Kumpirmahin ang pagtanggal",
		"term.history.notice":       "Makikita ng administrator ang mga utos sa Bash hanggang 72 oras.",
		"term.history":              "Kasaysayan ng command",
		"term.history.retention":    "Mga utos sa Bash sa nakaraang 72 oras. UTC ang oras.",
		"term.history.empty":        "Walang naitalang command.",
		"term.history.error":        "Hindi mabasa ang kasaysayan.",
	} {
		fil[k] = v
	}
}
