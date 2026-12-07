package web

// English text of the site list button and the cards at the end of the Overview tab.
func init() {
	for k, v := range map[string]string{
		"sites.manage": "Gérer",
		"ov.del.title": "Supprimer le site web",
		"ov.del.d":     "Supprime définitivement les fichiers, bases de données, compte système et configuration de ce site web. Cette action est irréversible.",
		"ov.del.btn":   "Supprimer le site web",
		"ps.title":     "Accélération du site web",
		"ps.sub":       "Minifie automatiquement le HTML, le CSS et le JS et optimise les images sur le serveur pour des pages plus rapides, sans modifier votre code.",
		"ps.on":        "Activée",
		"ps.off":       "Désactivée",
		"ps.gzip":      "Minifier et compresser le HTML, le CSS et le JS avant l'envoi au navigateur",
		"ps.cache":     "Optimiser et convertir les images (PNG→JPEG/WebP) pour réduire leur taille",
		"ps.btn.on":    "Activer l'accélération",
		"ps.btn.off":   "Désactiver l'accélération",
		"ps.note":      "Les fichiers optimisés sont mis en cache. La première requête peut être plus lente ; les suivantes sont plus rapides.",
		"ps.custom":    "Ce site web utilise une configuration nginx personnalisée dans l'onglet vHost. Ajoutez-y les directives pagespeed ou rétablissez la configuration par défaut.",
		"act.speed":    "Modifier les paramètres d'accélération du site web %s",
	} {
		fr[k] = v
	}
}
