package web

// English text of the service ports card on the firewall page.
func init() {
	for k, v := range map[string]string{
		"port.title":           "Mga port ng serbisyo",
		"port.sub":             "Ilipat ang SSH, ang panel, phpMyAdmin o webmail sa ibang port. Susunod ang firewall at fail2ban sa pagbabago.",
		"port.col.svc":         "Serbisyo",
		"port.col.now":         "Kasalukuyang port",
		"port.col.new":         "Bagong port",
		"port.svc.ssh":         "SSH",
		"port.svc.panel":       "Panel",
		"port.svc.pma":         "phpMyAdmin",
		"port.svc.webmail":     "Webmail",
		"port.none":            "Hindi naka-install",
		"port.pma.none":        "I-install muna ang phpMyAdmin sa pahina ng Mga Serbisyo.",
		"port.webmail.none":    "Magiging available kapag naka-install na ang panel.",
		"port.webmail.off":     "(gagamitin kapag naka-on ang webmail)",
		"port.busy":            "Tapusin muna ang pagbabago sa itaas.",
		"port.change":          "Baguhin",
		"port.cancel":          "Kanselahin, panatilihin ang lumang port",
		"port.open":            "Buksan ang panel sa port %d",
		"port.wait.ssh":        "Nakikinig na ngayon ang SSH sa %s pati sa %s.",
		"port.wait.ssh.d":      "Magbukas ng bagong SSH session sa port %s. Kapag gumana ito, isara ang lumang port. Mananatiling bukas ang mga session na bukas na. Kung walang gagawin, ang lumang port lang ang ibabalik pagkalipas ng 10 minuto.",
		"port.finish.ssh":      "Gumagana, isara ang %s",
		"port.wait.panel":      "Sumasagot na ngayon ang panel sa port %d pati sa %d.",
		"port.wait.panel.go":   "Buksan ang panel sa bagong port at tapusin ang pagbabago doon. Magbababala muli ang browser tungkol sa certificate kung self-signed ito. Kung walang gagawin, ang lumang port lang ang ibabalik pagkalipas ng 10 minuto.",
		"port.wait.panel.here": "Binuksan mo ang pahinang ito sa bagong port, kaya gumagana ito. Isara ang lumang port para tapusin.",
		"port.finish.panel":    "Isara ang port %d",
		"port.hint.two":        "Dalawang hakbang ang pagbabago ng SSH at panel: bubukas ang bagong port katabi ng luma, at isasara lang ang luma pagkatapos mong kumpirmahing gumagana ang bago.",
		"port.hint.provider":   "Kung may sariling firewall ang provider mo (security group), buksan muna ang bagong port doon. Hindi ito mababago ng panel.",
		"port.hint.detect":     "Natutukoy ang SSH port mula sa sshd, kahit na port maliban sa 22 ang itinakda ng provider. Palaging ginagamit ng terminal at file manager ang natukoy na port.",
		"port.fail":            "Hindi nabago ang port",
		"port.err.bad":         "Di-wastong port: %s.",
		"port.err.svc":         "Hindi kilalang serbisyo.",
		"port.err.waiting":     "May isa pang pagbabago ng port na hindi pa tapos. Tapusin o kanselahin muna ito.",
		"act.port.set":         "Baguhin ang port ng %s sa %d",
		"act.port.finish":      "Tapusin ang pagbabago ng port ng %s",
		"act.port.cancel":      "Kanselahin ang pagbabago ng port ng %s",
	} {
		fil[k] = v
	}
}
