package web

func init() {
	for k, v := range map[string]string{
		"kind.change":      "Changer le type de site",
		"kind.target":      "Nouveau type de site",
		"kind.configure":   "Configurer",
		"kind.change.hint": "Préparez les fichiers de l’application. Quitter le type statique suspend le déploiement automatique.",
		"kind.change.port": "Laissez vide pour utiliser le socket par défaut ou un port attribué automatiquement.",

		"kind.go":      "Go / binaire Linux",
		"new.desc.go":  "Exécuter une application HTTP compilée pour Linux, en Go ou dans un autre langage, comme service du site.",
		"new.go.entry": "Chemin de l’exécutable dans la racine du site. L’application écoute sur 127.0.0.1, au port défini par la variable PORT.",
		"go.run.hint":  "Téléversez le binaire avec le gestionnaire de fichiers, donnez au compte du site le droit de l’exécuter, puis appliquez la configuration.",
	} {
		fr[k] = v
	}
}
