package web

func init() {
	for k, v := range map[string]string{
		"page.sqlitebrowse":       "SQLite",
		"sqlite.browser.open":     "Manage",
		"sqlite.browser.note":     "Select a linked cell to edit its value. Preview: up to 50 tables, 20 columns and 20 rows; long values are shortened.",
		"sqlite.browser.tables":   "Tables",
		"sqlite.browser.error":    "Unable to open this SQLite preview.",
		"sqlite.note":             "SQLite databases are private and included in new signed backups.",
		"sqlite.restore.new":      "New database ID",
		"sqlite.confirm.site":     "Confirm website name",
		"sqlite.path":             "Database path",
		"sqlite.path.copy":        "Copy path",
		"sqlite.unavailable":      "Install SQLite in Services first.",
		"sqlite.remove.warn":      "Permanently delete this database file. Stop applications using it first, close connections and make a backup. Databases with active journal or WAL files are refused.",
		"sqlite.edit":             "Save change",
		"sqlite.value":            "Value",
		"sqlite.edit.unsupported": "This cell cannot be edited (binary data, generated columns, or values over 4096 bytes).",
		"sqlite.edit.error":       "The change could not be saved. The data may have changed; reload and try again.",
	} {
		en[k] = v
	}
}
