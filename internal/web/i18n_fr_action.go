package web

func init() {
	for k, v := range map[string]string{
		"action.group.site_extensions": "Modifier les extensions PHP",
		"page.action2fa":               "Confirmer l’action",
		"action.title":                 "Protection des actions",
		"action.scope":                 "Portée de la protection",
		"action.login":                 "Connexion uniquement",
		"action.advanced":              "Connexion et actions sélectionnées",
		"action.choose":                "Actions protégées",
		"action.scopehint":             "Choisissez les actions exigeant un nouveau code. Les permissions existantes restent applicables.",
		"action.fresh":                 "Utilisez un nouveau code. Un code déjà utilisé ne peut pas être réutilisé.",
		"action.save":                  "Enregistrer la protection",
		"action.saved":                 "Protection des actions enregistrée",
		"action.invalid":               "Choisissez une portée valide et au moins une action.",
		"action.expired":               "La confirmation a expiré ou est invalide. Relancez l’action.",
		"action.locked":                "Trop de tentatives ou d’actions en attente. Réessayez plus tard.",
		"action.wrong":                 "Code invalide ou déjà utilisé. Attendez le prochain code.",
		"action.confirmhint":           "Vérifiez l’action avant de saisir le code. La confirmation expire après deux minutes.",
		"action.confirm":               "Vérifier et continuer",
		"action.group.site_create":     "Créer des sites",
		"action.group.site_delete":     "Supprimer des sites",
		"action.group.site_kind":       "Changer le type de site",
		"action.group.db_delete":       "Supprimer des bases de données",
		"action.group.db_password":     "Modifier les mots de passe des bases",
		"action.group.backup_restore":  "Restaurer des sauvegardes",
		"action.group.vhost":           "Modifier la configuration Nginx",
		"action.group.terminal":        "Ouvrir le terminal",
		"action.group.ssh":             "Gérer les accès SSH/SFTP",
		"action.group.users":           "Gérer les comptes et permissions",
		"action.group.password":        "Modifier le mot de passe du compte",
		"action.group.security":        "Modifier les paramètres de sécurité",
		"action.group.services":        "Gérer les services",
		"action.group.update":          "Mettre à jour Mini Panel",
		"action.group.uninstall":       "Désinstaller Mini Panel",
	} {
		fr[k] = v
	}
}
