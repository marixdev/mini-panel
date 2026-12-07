package web

// English text of the sign-in, first-run and not-found pages.
func init() {
	for k, v := range map[string]string{
		"notfound.description":     "Cette adresse n'existe pas ou a changé. Vérifiez l'URL ou retournez à la page d'accueil.",
		"setup.description":        "Il s'agit du seul compte utilisé pour se connecter à Mini Panel. Choisissez votre nom d'utilisateur et votre mot de passe.",
		"setup.password.hint":      "12 caractères minimum. Vous pouvez utiliser une phrase secrète.",
		"login.code.hint":          "Saisissez le code à 6 chiffres de votre application d'authentification.",
		"login.description":        "Utilisez votre compte administrateur pour continuer.",
		"notfound.document.title":  "Page introuvable - Mini Panel",
		"setup.username.hint":      "lettres minuscules, chiffres et traits d'union uniquement",
		"setup.submit":             "Créer le compte et se connecter",
		"notfound.heading":         "Cette page est introuvable",
		"login.document.title":     "Connexion - Mini Panel",
		"setup.heading":            "Créez votre compte.",
		"foot.cpu":                 "%s CPU",
		"foot.ram":                 "%s RAM",
		"login.heading":            "Connectez-vous à votre panneau.",
		"setup.document.title":     "Configurer Mini Panel",
		"notfound.back":            "Retour",
		"setup.badge":              "CONFIGURATION INITIALE",
		"login.code.heading":       "Saisissez votre code de vérification.",
		"setup.password.confirm":   "Confirmer le mot de passe",
		"setup.locked":             "Ouvrez cette page avec le lien de configuration affiché à la fin de l'installation. Si vous ne l'avez plus, connectez-vous au serveur via SSH et exécutez :",
		"setup.locked.hint":        "Le lien ne fonctionne que jusqu'à la création du premier compte.",
		"notfound.home":            "Aller à la page d'accueil",
		"auth.username":            "Nom d'utilisateur",
		"auth.password.show.label": "Afficher le mot de passe",
		"auth.skip":                "Aller au formulaire",
		"auth.code":                "Code de vérification",
		"auth.signin":              "Se connecter",
		"auth.confirm":             "Confirmer",
		"auth.password":            "Mot de passe",
		"auth.password.show":       "Afficher",
		"auth.password.hide":       "Masquer",
		"language.label":           "Langue",
	} {
		fr[k] = v
	}
}
