package web

func init() {
	for k, v := range map[string]string{
		"sqlite.note":         "Les bases SQLite sont stockées hors de la racine web publique et incluses dans les nouvelles sauvegardes signées. La modification dans le navigateur n’est pas encore disponible.",
		"sqlite.restore.new":  "Nouvel identifiant de base",
		"sqlite.confirm.site": "Confirmer le nom du site",
	} {
		fr[k] = v
	}
}
