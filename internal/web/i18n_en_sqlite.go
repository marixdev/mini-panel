package web

func init() {
	for k, v := range map[string]string{
		"sqlite.note":         "SQLite databases are stored outside the public document root. New signed backups include them. Browser-based editing is not yet available.",
		"sqlite.restore.new":  "New database ID",
		"sqlite.confirm.site": "Confirm website name",
	} {
		en[k] = v
	}
}
