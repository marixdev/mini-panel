package web

// English text of the web mail card of a website.
func init() {
	for k, v := range map[string]string{
		"act.webmail":  "Modifier le webmail du site web %s",
		"wm.title":     "Webmail sur ce domaine",
		"wm.sub":       "Lisez et envoyez des e-mails depuis le chemin /webmail/ de ce site web. Aucun domaine ni certificat supplémentaire n'est nécessaire. Fonctionne aussi sur les sous-domaines.",
		"wm.on":        "Activé",
		"wm.off":       "Désactivé",
		"wm.btn.on":    "Activer le webmail",
		"wm.btn.off":   "Désactiver le webmail",
		"wm.note":      "Connectez-vous avec votre adresse e-mail complète et le mot de passe de la boîte de réception depuis n'importe quel domaine. Le webmail partage l'origine du site web : des vulnérabilités du site web pourraient exposer les e-mails à un attaquant. Activez-le uniquement sur des sites web de confiance.",
		"wm.needs.ssl": "Activez d'abord le SSL pour ce site web ; les mots de passe ne doivent pas être saisis sur une connexion non sécurisée.",
		"wm.custom":    "Ce site web utilise un vHost personnalisé. Ajoutez manuellement la configuration de /webmail/.",
		"wm.err.ssl":   "Activez d'abord le SSL : le webmail nécessite HTTPS.",
		"wm.err.off":   "Activez d'abord le serveur de messagerie et le webmail sur la page E-mail.",
		"wm.err.old":   "La version installée du webmail ne prend pas en charge /webmail/. Désactivez puis réactivez le webmail sur la page E-mail pour le mettre à jour.",
	} {
		fr[k] = v
	}
}
