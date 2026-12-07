package web

// English text of the "add a website" flow.
func init() {
	for k, v := range map[string]string{
		"page.sitenew":     "Magdagdag ng website",
		"sites.new":        "Magdagdag ng website",
		"new.title":        "Magdagdag ng website",
		"new.sub":          "Piliin ang uri ng website na gagawin.",
		"new.back":         "Bumalik",
		"new.create":       "Gumawa ng website",
		"new.desc.php":     "Isang PHP website tulad ng WordPress o Laravel. May sariling PHP process pool ang bawat website.",
		"new.desc.python":  "Isang Python application (Flask, Django, FastAPI…) na tumatakbo bilang serbisyo sa sarili nitong virtual environment, kung saan ipinapasa ng nginx ang mga request.",
		"new.desc.node":    "Isang Node.js application na tumatakbo bilang nakalaang serbisyo, kung saan ipinapasa ng nginx ang mga request.",
		"new.desc.static":  "Mag-serve ng mga umiiral na HTML, CSS at image file.",
		"new.desc.proxy":   "Ipasa ang lahat ng request sa ibang address, tulad ng application sa ibang server.",
		"f.hosts.hint":     "Isang domain, hal. example.com. I-configure ang www mamaya sa Overview at mag-isyu ng certificate sa tab na SSL.",
		"f.user":           "Account ng website",
		"f.user.hint":      "Ang pangunahing SSH/SFTP account para sa website na ito. Kinuha mula sa domain; maaari mo itong baguhin.",
		"f.password":       "Password ng account",
		"f.password.hint":  "Ginagamit para sa SSH/SFTP. Pagkatapos gawin, isang beses lang ito lalabas sa pahina ng resulta: i-save ito.",
		"f.password.gen":   "Gumawa ng bagong password",
		"f.password.empty": "Iwanang blangko para awtomatikong gumawa",
		"res.access":       "SSH/SFTP sign-in\n  server:   %s\n  username: %s\n  password: %s",
		"err.password":     "Di-wastong password: gumamit ng 12–64 na karakter na walang whitespace, quotes, backslash o backtick.",
		"err.sitename":     "Hindi makuha ang pangalan ng website mula sa domain. Suriin ang domain.",
		"err.kind":         "Di-wastong uri ng website.",
		"err.nohosts":      "Maglagay ng kahit isang domain.",
		"err.userreserved": "Nakareserba ng system ang pangalan ng account na %q. Pumili ng iba.",
		"err.userexists":   "Umiiral na ang account na %q sa server na ito. Pumili ng iba.",
		"err.userused":     "Ginagamit na ng website na %[2]q ang account na %[1]q. Pumili ng iba.",
		"err.siteused":     "May website na pinangalanang %q na.",
		"err.phpmissing":   "Hindi naka-install ang PHP %q. I-install gamit ang: mpn plan -php <version> -apply",
		"err.nodemissing":  "Hindi naka-install ang Node.js %q. I-install gamit ang: mpn plan -node <version> -apply",
		"new.nophp":        "Walang naka-install na bersyon ng PHP. I-install gamit ang: mpn plan -php 8.4 -apply",
		"new.nonode":       "Walang naka-install na bersyon ng Node.js. I-install gamit ang: mpn plan -node 22 -apply",
		"err.exitstatus":   "Nabigo ang command. Tingnan ang mga detalye ng resulta sa ibaba.",
	} {
		fil[k] = v
	}
}
