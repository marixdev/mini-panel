package web

func init() {
	for k, v := range map[string]string{
		"page.sqlitebrowse":     "SQLite",
		"sqlite.browser.open":   "Parcourir",
		"sqlite.browser.note":   "Aperçu en lecture seule : jusqu’à 50 tables, 20 colonnes et 20 lignes. Les valeurs longues sont tronquées.",
		"sqlite.browser.tables": "Tables",
		"sqlite.browser.error":  "Impossible d’ouvrir cet aperçu SQLite.",
		"sqlite.note":           "Les bases SQLite sont stockées hors de la racine web publique et incluses dans les nouvelles sauvegardes signées. La modification dans le navigateur n’est pas encore disponible.",
		"sqlite.restore.new":    "Nouvel identifiant de base",
		"sqlite.confirm.site":   "Confirmer le nom du site",
	} {
		fr[k] = v
	}
}
