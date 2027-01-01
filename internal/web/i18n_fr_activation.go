package web

func init() {
	for k, v := range map[string]string{
		"page.activation":         "Activer Mini Panel",
		"activation.description":  "Associez ce VPS à votre compte Mini Panel Community.",
		"activation.active":       "Activé",
		"activation.servers":      "Mes serveurs",
		"activation.instructions": "Copiez le code, confirmez-le dans votre compte Community, puis vérifiez l’activation.",
		"activation.link":         "Ouvrir l’activation Community",
		"activation.poll":         "Vérifier l’activation",
		"activation.privacy":      "Seuls le système d’exploitation et un identifiant IP protégé du serveur sont utilisés. Aucun mot de passe local ni donnée de site web ne sont envoyés.",
		"activation.begin":        "Démarrer l’activation gratuite",
		"activation.unavailable":  "Activation temporairement indisponible. Réessayez.",
		"activation.expired":      "Ce code d’activation a expiré. Recommencez.",
	} {
		fr[k] = v
	}
}
