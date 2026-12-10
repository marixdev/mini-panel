package web

func init() {
	for k, v := range map[string]string{
		"page.dashboard":        "Vue d’ensemble",
		"ui.operations":         "Exploitation",
		"ui.protection":         "Protection",
		"ui.observability":      "Surveillance",
		"ui.system":             "Système",
		"ui.keys":               "Raccourcis clavier",
		"ui.keys.single":        "Activer les raccourcis à une touche",
		"ui.search":             "Recherche rapide",
		"ui.search.placeholder": "Rechercher une page ou un site…",
		"ui.search.empty":       "Aucun résultat correspondant.",
		"ui.close":              "Fermer",
		"ui.open.source":        "Panneau de contrôle open source",
		"ui.recent":             "Activité récente",
		"ui.server":             "Informations du serveur",
		"ui.os":                 "Système d’exploitation",
		"ui.view.all":           "Tout afficher",
	} {
		fr[k] = v
	}
}
