package web

// English text of the shell of every page: the name, the navigation, the sign-in form and the errors of the first-run page.
func init() {
	for k, v := range map[string]string{
		"app.name":         "Mini Panel",
		"theme.toggle":     "Basculer entre le thème clair et le thème sombre",
		"nav.main":         "Navigation principale",
		"nav.skip":         "Aller au contenu",
		"login.title":      "Se connecter",
		"login.wrong":      "Nom d'utilisateur ou mot de passe incorrect.",
		"login.locked":     "Trop de tentatives échouées. Réessayez dans %d secondes.",
		"page.login":       "Se connecter",
		"page.setup":       "Configurer Mini Panel",
		"page.notfound":    "Page introuvable",
		"setup.err.user":   "Nom d'utilisateur non valide. Utilisez des lettres minuscules, des chiffres, des tirets ou des tirets bas, en commençant par une lettre.",
		"setup.err.short":  "Le mot de passe doit contenir au moins %d caractères.",
		"setup.err.long":   "Le mot de passe est trop long (256 caractères maximum).",
		"setup.err.match":  "Les mots de passe ne correspondent pas.",
		"setup.err.hash":   "Impossible de hacher le mot de passe. Veuillez réessayer.",
		"setup.err.nosave": "Impossible d'enregistrer le compte : le stockage des comptes n'a pas été configuré.",
		"setup.err.write":  "Impossible d'enregistrer le compte : %s",
	} {
		fr[k] = v
	}
}
