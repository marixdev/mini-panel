package web

// English text of the service ports card on the firewall page.
func init() {
	for k, v := range map[string]string{
		"port.title":           "Ports des services",
		"port.sub":             "Déplacez SSH, le panneau, phpMyAdmin ou le webmail vers un autre port. Le pare-feu et fail2ban suivent le changement.",
		"port.col.svc":         "Service",
		"port.col.now":         "Port actuel",
		"port.col.new":         "Nouveau port",
		"port.svc.ssh":         "SSH",
		"port.svc.panel":       "Panneau",
		"port.svc.pma":         "phpMyAdmin",
		"port.svc.webmail":     "Webmail",
		"port.none":            "Non installé",
		"port.pma.none":        "Installez d'abord phpMyAdmin depuis la page Services.",
		"port.webmail.none":    "Disponible une fois le panneau installé.",
		"port.webmail.off":     "(utilisé lorsque le webmail est activé)",
		"port.busy":            "Terminez d'abord la modification ci-dessus.",
		"port.change":          "Modifier",
		"port.cancel":          "Annuler, conserver l'ancien port",
		"port.open":            "Ouvrir le panneau sur le port %d",
		"port.wait.ssh":        "SSH écoute désormais sur %s ainsi que sur %s.",
		"port.wait.ssh.d":      "Ouvrez une nouvelle session SSH sur le port %s. Quand elle fonctionne, fermez l'ancien port. Les sessions ouvertes restent ouvertes. Sans action de votre part, seul l'ancien port est rétabli après 10 minutes.",
		"port.finish.ssh":      "Ça fonctionne, fermer %s",
		"port.wait.panel":      "Le panneau répond désormais sur le port %d ainsi que sur %d.",
		"port.wait.panel.go":   "Ouvrez le panneau sur le nouveau port et terminez la modification à partir de là. Le navigateur avertit à nouveau du certificat s'il est auto-signé. Sans action de votre part, seul l'ancien port est rétabli après 10 minutes.",
		"port.wait.panel.here": "Vous avez ouvert cette page sur le nouveau port, il fonctionne donc. Fermez l'ancien port pour terminer.",
		"port.finish.panel":    "Fermer le port %d",
		"port.hint.two":        "SSH et le panneau changent en deux étapes : le nouveau port s'ouvre à côté de l'ancien, et l'ancien ne se ferme qu'après votre confirmation que le nouveau fonctionne.",
		"port.hint.provider":   "Si votre hébergeur dispose de son propre pare-feu (groupe de sécurité), ouvrez d'abord le nouveau port à cet endroit. Le panneau ne peut pas le modifier.",
		"port.hint.detect":     "Le port SSH est détecté à partir de sshd, y compris lorsque l'hébergeur a défini un port autre que 22. Le terminal et le gestionnaire de fichiers utilisent toujours le port détecté.",
		"port.fail":            "Port non modifié",
		"port.err.bad":         "Port invalide : %s.",
		"port.err.svc":         "Service inconnu.",
		"port.err.waiting":     "Une autre modification de port n'est pas terminée. Terminez-la ou annulez-la d'abord.",
		"act.port.set":         "Changer le port de %s en %d",
		"act.port.finish":      "Terminer le changement de port de %s",
		"act.port.cancel":      "Annuler le changement de port de %s",
	} {
		fr[k] = v
	}
}
