package web

// English text of the vHost tab.
func init() {
	for k, v := range map[string]string{
		"tab.vhost":        "vHost",
		"vh.title":         "Configuration nginx du site web",
		"vh.sub":           "Modifiez directement le bloc server nginx de ce site web. Le panneau exécute nginx -t avant de le charger.",
		"vh.custom.badge":  "Configuration personnalisée",
		"vh.default.badge": "Générée par le panneau",
		"vh.custom.warn":   "Ce site web utilise votre configuration personnalisée. Les modifications du domaine, du SSL et des redirections sont refusées tant que vous n'avez pas restauré la configuration par défaut. Le renouvellement Let's Encrypt fonctionne toujours.",
		"vh.default.hint":  "Le panneau génère cette configuration à partir du domaine, du SSL et des paramètres du site web. L'enregistrement de vos modifications fait passer le site web à votre version personnalisée.",
		"vh.text":          "Configuration",
		"vh.hint":          "Maximum %d Ko. Si nginx -t échoue, la configuration en cours d'exécution est conservée.",
		"vh.hint.ssl":      "Le SSL est activé : conservez location /.well-known/acme-challenge/ afin que Let's Encrypt puisse renouveler le certificat.",
		"vh.save":          "Enregistrer et appliquer",
		"vh.reset.title":   "Restaurer la configuration par défaut",
		"vh.reset.warn":    "Votre configuration personnalisée sera supprimée et régénérée à partir des paramètres actuels. Copiez d'abord vos modifications ailleurs.",
		"vh.reset.btn":     "Restaurer par défaut",
		"act.vhost.save":   "Enregistrer la configuration nginx du site web %s",
		"act.vhost.reset":  "Réinitialiser la configuration nginx du site web %s",
		"vh.fail":          "Configuration non enregistrée",
		"vh.err.check":     "Configuration invalide : %s.",
		"vh.err.nginx":     "Application impossible. La configuration en cours d'exécution a été conservée ; consultez les erreurs nginx ci-dessous.",
		"vh.err.custom":    "Cette opération est indisponible tant que le site web utilise une configuration nginx personnalisée. Restaurez d'abord la configuration par défaut dans l'onglet vHost.",
	} {
		fr[k] = v
	}
}
