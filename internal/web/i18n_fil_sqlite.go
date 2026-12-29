package web

func init() {
	for k, v := range map[string]string{
		"page.sqlitebrowse":     "SQLite",
		"sqlite.browser.open":   "Tingnan",
		"sqlite.browser.note":   "Read-only na preview: hanggang 50 table, 20 column at 20 row. Pinaikli ang mahahabang value.",
		"sqlite.browser.tables": "Mga table",
		"sqlite.browser.error":  "Hindi mabuksan ang preview ng SQLite.",
		"sqlite.note":           "Ang mga SQLite database ay nakaimbak sa labas ng pampublikong web root at kasama sa mga bagong nilagdaang backup. Hindi pa magagamit ang pag-edit sa browser.",
		"sqlite.restore.new":    "Bagong database ID",
		"sqlite.confirm.site":   "Kumpirmahin ang pangalan ng website",
	} {
		fil[k] = v
	}
}
