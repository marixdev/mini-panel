package web

// English text of the web mail card of a website.
func init() {
	for k, v := range map[string]string{
		"act.webmail":  "Baguhin ang webmail para sa website na %s",
		"wm.title":     "Webmail sa domain na ito",
		"wm.sub":       "Magbasa at magpadala ng mail sa path na /webmail/ ng website na ito. Hindi kailangan ng karagdagang domain o certificate. Gumagana rin sa mga subdomain.",
		"wm.on":        "Naka-enable",
		"wm.off":       "Naka-disable",
		"wm.btn.on":    "I-enable ang webmail",
		"wm.btn.off":   "I-disable ang webmail",
		"wm.note":      "Mag-sign in gamit ang iyong buong email address at password ng mailbox mula sa anumang domain. Magkapareho ng origin ang webmail at website: ang mga kahinaan sa website ay maaaring maglantad ng mail sa umaatake. I-enable lamang sa mga pinagkakatiwalaang website.",
		"wm.needs.ssl": "I-enable muna ang SSL para sa website na ito; hindi dapat maglagay ng mga password sa hindi secure na koneksyon.",
		"wm.custom":    "Gumagamit ang website na ito ng custom na vHost. Idagdag nang mano-mano ang configuration ng /webmail/.",
		"wm.err.ssl":   "I-enable muna ang SSL: kailangan ng webmail ang HTTPS.",
		"wm.err.off":   "I-enable muna ang mail server at webmail sa pahina ng Email.",
		"wm.err.old":   "Hindi sinusuportahan ng naka-install na bersyon ng webmail ang /webmail/. I-disable at i-enable muli ang webmail sa pahina ng Email para mag-update.",
	} {
		fil[k] = v
	}
}
