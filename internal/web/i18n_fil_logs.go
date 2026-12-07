package web

// English text of the Logs tab of a website.
func init() {
	for k, v := range map[string]string{
		"tab.logs":        "Mga log",
		"log.title":       "Mga log ng website",
		"log.sub":         "Pinakabagong mga linya ng log, ang pinakabago ay nasa ibaba. Read-only.",
		"log.kinds":       "Uri ng log",
		"log.kind.access": "Access",
		"log.kind.error":  "Error",
		"log.kind.app":    "Application",
		"log.search":      "Ipakita lang ang mga linyang naglalaman ng",
		"log.search.ph":   "hal. 404, IP address o path",
		"log.lines":       "Mga linya",
		"log.show":        "Ipakita",
		"log.size":        "Buong laki ng file",
		"log.matched":     "Mga tumutugmang linya",
		"log.truncated":   "Malaking file: dulo lang ang hinahanap",
		"log.view":        "Mga laman ng log",
		"log.missing":     "Wala pang log sa %s. Gagawin ito kapag natanggap na ng website ang unang request.",
		"log.empty":       "Walang laman ang log.",
		"log.nomatch":     "Walang tumutugmang linya sa dulo ng log na ito.",
		"log.hint":        "Nagtatala ang mga access log ng mga request; nagtatala ang mga error log ng mga error ng nginx. Ang mga log ng Node at Python application ay mula sa serbisyo ng website. Araw-araw na ni-rotate ang mga log at 14 na kopya ang itinatago.",
		"log.err.query":   "Di-wastong teksto sa paghahanap; hindi nailapat ang filter.",
	} {
		fil[k] = v
	}
}
