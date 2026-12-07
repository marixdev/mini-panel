package web

// English text of the certificate card of the security page: the certificate of the panel and of the database browser, which share one.
func init() {
	for k, v := range map[string]string{
		"psl.title":            "Certificat SSL du panneau",
		"psl.sub":              "Le panneau et phpMyAdmin partagent un même certificat, ce qui supprime les avertissements du navigateur sur les deux ports lors d'un accès par domaine.",
		"psl.mode.selfsigned":  "Auto-signé",
		"psl.mode.letsencrypt": "Let's Encrypt",
		"psl.mode.custom":      "Certificat personnalisé",
		"psl.selfsigned.d":     "Le panneau utilise un certificat auto-signé, ce qui provoque des avertissements du navigateur. Faites pointer un domaine vers ce serveur et émettez un certificat ci-dessous.",
		"psl.domain":           "Domaine",
		"psl.urls":             "Adresses d'accès",
		"psl.panel":            "Panneau",
		"psl.pma":              "phpMyAdmin",
		"psl.notcover":         "Le certificat actuel ne couvre pas ce domaine.",
		"psl.auto":             "Let's Encrypt, renouvelé automatiquement 30 jours avant l'expiration grâce au minuteur de renouvellement des sites web.",
		"psl.manual":           "Les certificats personnalisés ne se renouvellent pas automatiquement. Remplacez-les avant leur expiration.",
		"psl.le.title":         "Émettre avec Let's Encrypt",
		"psl.le.desc":          "Gratuit. Le panneau vérifie le DNS, ouvre un bloc serveur nginx sur le port 80 pour la validation et installe le certificat pour les deux ports.",
		"psl.le.btn":           "Émettre le certificat",
		"psl.le.replace":       "Réémettre",
		"psl.le.hint":          "Faites pointer l'enregistrement A du domaine vers %s et ouvrez le port 80 à Internet, y compris dans le pare-feu de votre hébergeur. Utilisez un domaine distinct pour le panneau.",
		"psl.own.title":        "Utiliser un certificat personnalisé",
		"psl.own.desc":         "Collez un certificat acheté ou émis par un tiers qui couvre le domaine ci-dessus.",
		"psl.own.btn":          "Installer le certificat",
		"psl.relogin":          "Après la modification, ouvrez le panneau avec le nouveau domaine et reconnectez-vous. Les sessions sont liées à leur adresse d'origine.",
		"psl.off.title":        "Revenir au certificat auto-signé",
		"psl.off.warn":         "Le panneau ne répondra plus sur ce domaine. L'accès restera possible par IP avec un certificat auto-signé.",
		"psl.off.btn":          "Utiliser un certificat auto-signé",
		"psl.fail":             "Action non terminée",
		"psl.err.domain":       "Saisissez un domaine en minuscules contenant un point, par ex. panel.example.com. Les adresses IP ne sont pas prises en charge.",
		"psl.err.nokey":        "Collez la clé privée du certificat.",
		"psl.err.site":         "Ce domaine appartient à un site web. Utilisez un nom distinct pour le panneau, par ex. panel.example.com.",
		"psl.err.dns":          "Le domaine ne pointe pas vers ce serveur. Vérifiez l'enregistrement A et réessayez dans quelques minutes.",
		"act.psl.le":           "Émettre un certificat Let's Encrypt pour le panneau",
		"act.psl.custom":       "Installer un certificat personnalisé pour le panneau",
		"act.psl.off":          "Restaurer le certificat auto-signé du panneau",
	} {
		fr[k] = v
	}
}
