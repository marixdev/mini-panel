package web

func init() {
	for k, v := range map[string]string{
		"kind.go":           "Go / binaire Linux",
		"new.desc.go":       "Exécuter une application HTTP compilée pour Linux, en Go ou dans un autre langage, comme service du site.",
		"new.go.entry":      "Chemin de l’exécutable dans la racine du site. L’application écoute sur 127.0.0.1, au port défini par la variable PORT.",
		"go.run.hint":       "Téléversez le binaire avec le gestionnaire de fichiers, donnez au compte du site le droit de l’exécuter, puis appliquez la configuration.",
		"page.benix":        "Benix",
		"benix.intro":       "Installer Benix %s depuis GitHub. Le site et l’API partagent un domaine.",
		"benix.deploy":      "Déployer Benix",
		"benix.apply":       "Appliquer et redémarrer",
		"benix.empty":       "Aucun site Benix n’est configuré.",
		"benix.dns":         "Faites pointer le domaine vers ce serveur et émettez un certificat dans l’onglet SSL du site.",
		"benix.benchmark":   "Test de performance du VPS",
		"benix.local":       "Mesurez le processeur, la mémoire et le disque de ce VPS. Le résultat reste dans cette session pendant 30 minutes, sauf publication.",
		"benix.running":     "Test en cours. La page se met à jour automatiquement.",
		"benix.disk":        "Performances du disque",
		"benix.average":     "Moyenne",
		"benix.round":       "Essai %d",
		"benix.seq.write":   "Écriture séquentielle",
		"benix.seq.read":    "Lecture séquentielle",
		"benix.latency":     "Latence",
		"benix.block":       "Taille de bloc",
		"benix.read.iops":   "IOPS en lecture",
		"benix.write.iops":  "IOPS en écriture",
		"benix.read.bw":     "Débit en lecture",
		"benix.write.bw":    "Débit en écriture",
		"benix.network":     "Vitesse du réseau",
		"benix.endpoint":    "Serveur de test",
		"benix.download":    "Réception",
		"benix.upload":      "Envoi",
		"benix.run":         "Lancer le test",
		"benix.metric":      "Mesure",
		"benix.value":       "Résultat",
		"benix.public":      "Voir le rapport public",
		"benix.publish":     "Publier le résultat",
		"benix.needs.https": "Déployez Benix et activez HTTPS pour publier ce résultat.",
		"benix.expired":     "Le résultat a expiré, a été remplacé ou est en cours de publication.",
	} {
		fr[k] = v
	}
}
