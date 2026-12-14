package web

func init() {
	for k, v := range map[string]string{
		"kind.go":      "Go / binaire Linux",
		"new.desc.go":  "Exécuter une application HTTP compilée pour Linux, en Go ou dans un autre langage, comme service du site.",
		"new.go.entry": "Chemin de l’exécutable dans la racine du site. L’application écoute sur 127.0.0.1, au port défini par la variable PORT.",
		"go.run.hint":  "Téléversez le binaire avec le gestionnaire de fichiers, donnez au compte du site le droit de l’exécuter, puis appliquez la configuration.",
	} {
		fr[k] = v
	}
}
