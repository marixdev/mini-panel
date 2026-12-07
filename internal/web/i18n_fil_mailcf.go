package web

// English text of the page that adds the DNS records of a mail domain to Cloudflare.
func init() {
	for k, v := range map[string]string{
		"page.emailcf":          "Magdagdag ng DNS sa pamamagitan ng Cloudflare",
		"act.mail.cf":           "Idagdag sa Cloudflare ang mga DNS record para sa mail domain na %s",
		"mail.cf.btn":           "Magdagdag ng DNS sa pamamagitan ng Cloudflare",
		"mail.cf.back":          "Bumalik sa Email",
		"mail.cf.title":         "Idagdag ang mga DNS record sa Cloudflare",
		"mail.cf.sub":           "Gumagamit ang domain na %s ng mga nameserver ng Cloudflare. Maidaragdag ng panel para sa iyo ang mga record sa ibaba.",
		"mail.cf.recs":          "Mga record na idaragdag",
		"mail.cf.hostnote":      "Kung walang A record ang mail hostname na %s at may public IP ang server na ito, magdaragdag din ng A record na walang proxy. Mananatili ang mga kasalukuyang record.",
		"mail.cf.token.title":   "Payagan ang panel na mag-edit ng DNS para sa domain na ito",
		"mail.cf.step1.a":       "Buksan ang pahina ng paggawa ng API token ng Cloudflare:",
		"mail.cf.step2":         "Piliin ang Create Token, pagkatapos ang template na Edit zone DNS.",
		"mail.cf.step3":         "Sa Zone Resources, piliin ang zone na %s. Mga kinakailangang permission: Zone · DNS · Edit at Zone · Zone · Read.",
		"mail.cf.step4":         "Gawin ang token at i-paste ito sa ibaba. Tanggalin ito sa Cloudflare pagkatapos gamitin.",
		"mail.cf.token":         "API token",
		"mail.cf.token.hint":    "Para lang sa operasyong ito at hindi ise-save sa server.",
		"mail.cf.add":           "Idagdag ang mga record",
		"mail.cf.zone":          "Zone: %s",
		"mail.cf.st.added":      "Naidagdag",
		"mail.cf.st.exists":     "Umiiral na",
		"mail.cf.st.conflict":   "May salungat na kasalukuyang record",
		"mail.cf.st.failed":     "Nabigo",
		"mail.cf.nohostip":      "Walang natukoy na pampublikong IP; hindi naidagdag ang A record para sa %s. Idagdag ito nang mano-mano.",
		"mail.cf.conflict":      "May umiiral na record na sumasalungat. Hindi ito ino-overwrite o binubura ng panel. Suriin at baguhin ito nang mano-mano sa Cloudflare.",
		"mail.cf.err.token":     "Di-wastong API token. Gumamit ng 20–128 titik, numero, underscore o hyphen.",
		"mail.cf.err.nodomain":  "Hindi pa naidaragdag ang domain na ito sa mail server.",
		"mail.cf.err.badtoken":  "Tinanggihan ng Cloudflare ang API token na ito. Suriin ang token.",
		"mail.cf.err.noperm":    "Kulang ang mga pahintulot ng token. Ibigay ang Zone · DNS · Edit at Zone · Zone · Read para sa tamang zone.",
		"mail.cf.err.nozone":    "Hindi ma-access ng token ang zone para sa domain na ito. Piliin ang tamang zone kapag ginagawa ito.",
		"mail.cf.err.ratelimit": "Naabot na ang rate limit ng Cloudflare. Subukan muli pagkalipas ng isang minuto.",
		"mail.cf.err.network":   "Hindi makakonekta sa Cloudflare mula sa server na ito.",
		"mail.cf.err.off":       "I-enable muna ang mail server.",
	} {
		fil[k] = v
	}
}
