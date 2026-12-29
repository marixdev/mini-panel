package web

func init() {
	for k, v := range map[string]string{
		"sqlite.note":         "Ang mga SQLite database ay nakaimbak sa labas ng pampublikong web root at kasama sa mga bagong nilagdaang backup. Hindi pa magagamit ang pag-edit sa browser.",
		"sqlite.restore.new":  "Bagong database ID",
		"sqlite.confirm.site": "Kumpirmahin ang pangalan ng website",
	} {
		fil[k] = v
	}
}
