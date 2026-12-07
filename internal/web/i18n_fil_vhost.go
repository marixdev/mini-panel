package web

// English text of the vHost tab.
func init() {
	for k, v := range map[string]string{
		"tab.vhost":        "vHost",
		"vh.title":         "Nginx configuration ng website",
		"vh.sub":           "Direktang i-edit ang nginx server block ng website na ito. Pinapatakbo ng panel ang nginx -t bago ito i-load.",
		"vh.custom.badge":  "Custom na configuration",
		"vh.default.badge": "Binuo ng panel",
		"vh.custom.warn":   "Gumagamit ang website na ito ng iyong custom na configuration. Tinatanggihan ang mga pagbabago sa domain, SSL at redirect hangga't hindi mo ibinabalik ang default. Gumagana pa rin ang pag-renew ng Let's Encrypt.",
		"vh.default.hint":  "Binubuo ng panel ang configuration na ito mula sa domain, SSL at mga setting ng website. Kapag nag-save ng mga edit, lilipat ang website sa iyong custom na bersyon.",
		"vh.text":          "Configuration",
		"vh.hint":          "Maximum na %d KB. Kung pumalya ang nginx -t, pananatilihin ang kasalukuyang tumatakbong configuration.",
		"vh.hint.ssl":      "Naka-enable ang SSL: panatilihin ang location /.well-known/acme-challenge/ para ma-renew ng Let's Encrypt ang certificate.",
		"vh.save":          "I-save at i-apply",
		"vh.reset.title":   "Ibalik ang default na configuration",
		"vh.reset.warn":    "Itatapon ang iyong custom na configuration at bubuuin muli mula sa kasalukuyang mga setting. Kopyahin muna sa ibang lugar ang iyong mga edit.",
		"vh.reset.btn":     "Ibalik ang default",
		"act.vhost.save":   "I-save ang nginx configuration para sa website na %s",
		"act.vhost.reset":  "I-reset ang nginx configuration para sa website na %s",
		"vh.fail":          "Hindi na-save ang configuration",
		"vh.err.check":     "Di-wastong configuration: %s.",
		"vh.err.nginx":     "Hindi na-apply. Pinanatili ang tumatakbong configuration; tingnan ang mga nginx error sa ibaba.",
		"vh.err.custom":    "Hindi available ang operasyong ito habang gumagamit ang website ng custom na nginx configuration. Ibalik muna ang default sa tab na vHost.",
	} {
		fil[k] = v
	}
}
