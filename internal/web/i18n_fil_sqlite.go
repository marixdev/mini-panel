package web

func init() {
	for k, v := range map[string]string{
		"page.sqlitebrowse":       "SQLite",
		"sqlite.browser.open":     "Pamahalaan",
		"sqlite.browser.note":     "Piliin ang naka-link na cell para i-edit. Preview: hanggang 50 table, 20 column at 20 row; pinaikli ang mahahabang value.",
		"sqlite.browser.tables":   "Mga table",
		"sqlite.browser.error":    "Hindi mabuksan ang preview ng SQLite.",
		"sqlite.note":             "Pribado ang SQLite database at kasama sa bagong signed backup.",
		"sqlite.restore.new":      "Bagong database ID",
		"sqlite.confirm.site":     "Kumpirmahin ang pangalan ng website",
		"sqlite.path":             "Path ng database",
		"sqlite.path.copy":        "Kopyahin ang path",
		"sqlite.unavailable":      "I-install muna ang SQLite sa Mga Serbisyo.",
		"sqlite.remove.warn":      "Permanenteng burahin. Ihinto ang app, isara ang mga koneksyon at gumawa ng backup. Hindi mabubura habang may journal o WAL file.",
		"sqlite.edit":             "I-save ang pagbabago",
		"sqlite.value":            "Value",
		"sqlite.edit.unsupported": "Hindi mae-edit ang cell (binary, generated column, o higit 4096 byte).",
		"sqlite.edit.error":       "Hindi na-save. I-reload at subukan muli.",
	} {
		fil[k] = v
	}
}
