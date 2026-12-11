package web

// English text of the terminal.
func init() {
	for k, v := range map[string]string{
		"tab.terminal":              "Terminal",
		"term.hint":                 "Connecté avec le compte du site web. Le panneau ne conserve pas ce que vous saisissez ou voyez ici.",
		"term.connecting":           "Connexion…",
		"term.connected":            "Connecté",
		"term.closed":               "Session terminée",
		"term.failed":               "Échec de la connexion",
		"term.off":                  "Activez d'abord l'accès SSH/SFTP pour ce site web dans l'onglet",
		"term.loginfail":            "Impossible de se connecter avec le compte du site web. Vérifiez la clé du panneau dans l'onglet SSH/SFTP.",
		"term.toomany":              "Trop de terminaux ouverts. Fermez-en quelques-uns et réessayez.",
		"term.snippets":             "Commandes enregistrées",
		"term.snippets.hint":        "Enregistrées dans ce navigateur pour ce site et ce compte. Insérez la commande à l’invite du shell, vérifiez-la puis appuyez sur Entrée.",
		"term.snippets.insert":      "Insérer dans le terminal",
		"term.snippets.invalid":     "Saisissez un nom et une commande sur une ligne sans caractères de contrôle.",
		"term.snippets.unavailable": "Impossible de lire ou d’enregistrer les commandes dans ce navigateur.",
	} {
		fr[k] = v
	}
}
