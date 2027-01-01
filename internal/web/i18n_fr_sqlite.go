package web

func init() {
	for k, v := range map[string]string{
		"page.sqlitebrowse":       "SQLite",
		"sqlite.browser.open":     "Gérer",
		"sqlite.browser.note":     "Sélectionnez une cellule liée pour la modifier. Aperçu : 50 tables, 20 colonnes et 20 lignes au maximum ; les valeurs longues sont abrégées.",
		"sqlite.browser.tables":   "Tables",
		"sqlite.browser.error":    "Impossible d’ouvrir cet aperçu SQLite.",
		"sqlite.note":             "Les bases SQLite sont privées et incluses dans les nouvelles sauvegardes signées.",
		"sqlite.restore.new":      "Nouvel identifiant de base",
		"sqlite.confirm.site":     "Confirmer le nom du site",
		"sqlite.path":             "Chemin de la base",
		"sqlite.path.copy":        "Copier le chemin",
		"sqlite.unavailable":      "Installez d’abord SQLite dans Services.",
		"sqlite.remove.warn":      "Suppression définitive. Arrêtez les applications, fermez les connexions et effectuez une sauvegarde. Les fichiers journal ou WAL empêchent la suppression.",
		"sqlite.edit":             "Enregistrer",
		"sqlite.value":            "Valeur",
		"sqlite.edit.unsupported": "Cellule non modifiable (binaire, générée ou supérieure à 4096 octets).",
		"sqlite.edit.error":       "Modification impossible. Actualisez et réessayez.",
	} {
		fr[k] = v
	}
}
