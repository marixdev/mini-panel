package web

// English text of the Logs tab of a website.
func init() {
	for k, v := range map[string]string{
		"tab.logs":        "Journaux",
		"log.title":       "Journaux du site web",
		"log.sub":         "Dernières lignes du journal, les plus récentes en bas. Lecture seule.",
		"log.kinds":       "Type de journal",
		"log.kind.access": "Accès",
		"log.kind.error":  "Erreurs",
		"log.kind.app":    "Application",
		"log.search":      "Afficher uniquement les lignes contenant",
		"log.search.ph":   "p. ex. 404, une adresse IP ou un chemin",
		"log.lines":       "Lignes",
		"log.show":        "Afficher",
		"log.size":        "Taille totale du fichier",
		"log.matched":     "Lignes correspondantes",
		"log.truncated":   "Fichier volumineux : recherche limitée à la fin",
		"log.view":        "Contenu du journal",
		"log.missing":     "Aucun journal à l'emplacement %s pour le moment. Il est créé à la première requête reçue par le site web.",
		"log.empty":       "Le journal est vide.",
		"log.nomatch":     "Aucune ligne correspondante à la fin de ce journal.",
		"log.hint":        "Les journaux d'accès enregistrent les requêtes ; les journaux d'erreurs enregistrent les erreurs nginx. Les journaux d'application Node et Python proviennent du service du site web. Les journaux sont archivés chaque jour et 14 copies sont conservées.",
		"log.err.query":   "Texte de recherche invalide ; le filtre n'a pas été appliqué.",
	} {
		fr[k] = v
	}
}
