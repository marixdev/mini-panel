package web

// English text of the page that adds the DNS records of a mail domain to Cloudflare.
func init() {
	for k, v := range map[string]string{
		"page.emailcf":          "Ajouter le DNS via Cloudflare",
		"act.mail.cf":           "Ajouter les enregistrements DNS du domaine de messagerie %s à Cloudflare",
		"mail.cf.btn":           "Ajouter le DNS via Cloudflare",
		"mail.cf.back":          "Retour à la messagerie",
		"mail.cf.title":         "Ajouter les enregistrements DNS à Cloudflare",
		"mail.cf.sub":           "Le domaine %s utilise les serveurs de noms de Cloudflare. Le panneau peut ajouter pour vous les enregistrements ci-dessous.",
		"mail.cf.recs":          "Enregistrements à ajouter",
		"mail.cf.hostnote":      "Si le nom d'hôte de messagerie %s n'a pas d'enregistrement A et que ce serveur a une IP publique, un enregistrement A sans proxy est également ajouté. Les enregistrements existants sont conservés.",
		"mail.cf.token.title":   "Autoriser le panneau à modifier le DNS de ce domaine",
		"mail.cf.step1.a":       "Ouvrez la page de création de jeton API de Cloudflare :",
		"mail.cf.step2":         "Choisissez Create Token, puis le modèle Edit zone DNS.",
		"mail.cf.step3":         "Sous Zone Resources, sélectionnez la zone %s. Autorisations requises : Zone · DNS · Edit et Zone · Zone · Read.",
		"mail.cf.step4":         "Créez le jeton et collez-le ci-dessous. Supprimez-le dans Cloudflare après utilisation.",
		"mail.cf.token":         "Jeton API",
		"mail.cf.token.hint":    "Utilisé uniquement pour cette opération et jamais stocké sur le serveur.",
		"mail.cf.add":           "Ajouter les enregistrements",
		"mail.cf.zone":          "Zone : %s",
		"mail.cf.st.added":      "Ajouté",
		"mail.cf.st.exists":     "Existe déjà",
		"mail.cf.st.conflict":   "En conflit avec un enregistrement existant",
		"mail.cf.st.failed":     "Échec",
		"mail.cf.nohostip":      "Aucune IP publique détectée ; l'enregistrement A pour %s n'a pas été ajouté. Ajoutez-le manuellement.",
		"mail.cf.conflict":      "Un enregistrement existant est en conflit. Le panneau ne l'écrase ni ne le supprime. Vérifiez-le et modifiez-le manuellement dans Cloudflare.",
		"mail.cf.err.token":     "Jeton d'API invalide. Utilisez de 20 à 128 lettres, chiffres, tirets bas ou tirets.",
		"mail.cf.err.nodomain":  "Ce domaine n'a pas été ajouté au serveur de messagerie.",
		"mail.cf.err.badtoken":  "Cloudflare a rejeté ce jeton d'API. Vérifiez le jeton.",
		"mail.cf.err.noperm":    "Autorisations du jeton insuffisantes. Accordez Zone · DNS · Edit et Zone · Zone · Read pour la bonne zone.",
		"mail.cf.err.nozone":    "Le jeton n'a pas accès à une zone pour ce domaine. Sélectionnez la bonne zone lors de sa création.",
		"mail.cf.err.ratelimit": "Limite de requêtes Cloudflare atteinte. Réessayez dans une minute.",
		"mail.cf.err.network":   "Impossible de se connecter à Cloudflare depuis ce serveur.",
		"mail.cf.err.off":       "Activez d'abord le serveur de messagerie.",
	} {
		fr[k] = v
	}
}
