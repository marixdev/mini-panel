package web

func init() {
	for k, v := range map[string]string{
		"page.sqlitebrowse":     "SQLite",
		"sqlite.browser.open":   "Explorar",
		"sqlite.browser.note":   "Pré-visualização só de leitura: até 50 tabelas, 20 colunas e 20 linhas. Valores longos são abreviados.",
		"sqlite.browser.tables": "Tabelas",
		"sqlite.browser.error":  "Não foi possível abrir a pré-visualização SQLite.",
		"sqlite.note":           "Os bancos SQLite ficam fora do diretório web público e são incluídos nos novos backups assinados. A edição pelo navegador ainda não está disponível.",
		"sqlite.restore.new":    "Novo ID do banco",
		"sqlite.confirm.site":   "Confirmar nome do site",
	} {
		pt[k] = v
	}
}
