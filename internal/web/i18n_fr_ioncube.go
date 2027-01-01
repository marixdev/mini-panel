package web

func init() {
	for k, v := range map[string]string{
		"ioncube.unavailable":  "ionCube indisponible",
		"ioncube.selection":    "PHP reste utilisable sans ionCube. Choisissez une version compatible si votre application en a besoin.",
		"ioncube.current":      "ionCube Loader est indisponible pour PHP %s.",
		"ioncube.php80":        "Aucun chargeur compatible PHP 8.0 inclus.",
		"ioncube.alpinearm":    "Aucun chargeur compatible Alpine ARM64 (musl) inclus.",
		"ioncube.alpinelegacy": "Aucun chargeur Alpine compatible PHP 5.6 ou 7.0 inclus.",
		"ioncube.elarm":        "L'ancien chargeur ARM64 est incompatible avec SELinux enforcing sur EL9/10.",
		"ioncube.noloader":     "Le chargeur compatible est absent ou a échoué au contrôle d’exécution.",
	} {
		fr[k] = v
	}
}
