package web

// English text of the terminal.
func init() {
	for k, v := range map[string]string{
		"tab.terminal":              "Terminal",
		"term.hint":                 "Connecté avec le compte du site web.",
		"term.connecting":           "Connexion…",
		"term.connected":            "Connecté",
		"term.closed":               "Session terminée",
		"term.failed":               "Échec de la connexion",
		"term.off":                  "Activez d'abord l'accès SSH/SFTP pour ce site web dans l'onglet",
		"term.loginfail":            "Impossible de se connecter avec le compte du site web. Vérifiez la clé du panneau dans l'onglet SSH/SFTP.",
		"term.toomany":              "Trop de terminaux ouverts. Fermez-en quelques-uns et réessayez.",
		"term.snippets":             "Commandes enregistrées",
		"term.snippets.add":         "Nouvelle commande enregistrée",
		"term.snippets.insert":      "Insérer dans le terminal",
		"term.snippets.invalid":     "Saisissez un nom et une commande sur une ligne sans caractères de contrôle.",
		"term.snippets.unavailable": "Impossible de lire ou d’enregistrer les commandes sur le serveur.",
		"site.insights.hint":        "Mesurez le site avec Google Lighthouse.",
		"site.insights.open":        "Tester les performances",
		"site.insights.mobile":      "Mobile",
		"site.insights.desktop":     "Ordinateur",
		"site.insights.score":       "Score de performance",

		"site.insights.error":       "Google n’a renvoyé aucun rapport.",
		"site.insights.quota":       "Le quota PageSpeed est épuisé. Utilisez une clé dédiée ou ouvrez Google.",
		"site.insights.key.error":   "Vérifiez la clé API et les droits dans Google Cloud.",
		"site.insights.audit.error": "Lighthouse n’a pas terminé la mesure.",
		"site.insights.google":      "Ouvrir PageSpeed Insights sur Google",
		"site.insights.key.set":     "Enregistrée",
		"site.dns.hint":             "Connectez un jeton API avec les droits Zone Read et DNS Edit pour les zones à gérer.",
		"site.dns.error":            "Échec de la requête Cloudflare. Vérifiez le jeton et l’enregistrement.",
		"page.cloudflare-dns":       "Cloudflare DNS",
		"site.dns.legacy":           "Utiliser une connexion existante",
		"site.dns.open":             "Ouvrir la zone",
		"site.dns.connect":          "Connecter Cloudflare",
		"site.dns.disconnect":       "Déconnecter",
		"site.dns.add":              "Ajouter un enregistrement DNS",
		"site.dns.value":            "Valeur",
		"site.dns.priority":         "Priorité",
		"site.dns.confirm":          "Confirmer la suppression",
		"term.history.notice":       "Les administrateurs peuvent voir les commandes Bash pendant 72 heures.",
		"term.history":              "Historique des commandes",
		"term.history.retention":    "Commandes Bash des 72 dernières heures. Horaires en UTC.",
		"term.history.empty":        "Aucune commande enregistrée.",
		"term.history.error":        "Impossible de lire l’historique.",
	} {
		fr[k] = v
	}
}
