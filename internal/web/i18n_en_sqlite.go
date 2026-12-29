package web

func init() {
	for k, v := range map[string]string{
		"page.sqlitebrowse":     "SQLite",
		"sqlite.browser.open":   "Browse",
		"sqlite.browser.note":   "Read-only preview: up to 50 tables, 20 columns and 20 rows. Long values are shortened.",
		"sqlite.browser.tables": "Tables",
		"sqlite.browser.error":  "Unable to open this SQLite preview.",
		"sqlite.note":           "SQLite databases are stored outside the public document root. New signed backups include them. Browser-based editing is not yet available.",
		"sqlite.restore.new":    "New database ID",
		"sqlite.confirm.site":   "Confirm website name",
	} {
		en[k] = v
	}
}
