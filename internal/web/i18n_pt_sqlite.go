package web

func init() {
	for k, v := range map[string]string{
		"page.sqlitebrowse":       "SQLite",
		"sqlite.browser.open":     "Gerir",
		"sqlite.browser.note":     "Selecione uma célula com ligação para editar. Pré-visualização: até 50 tabelas, 20 colunas e 20 linhas; valores longos são abreviados.",
		"sqlite.browser.tables":   "Tabelas",
		"sqlite.browser.error":    "Não foi possível abrir a pré-visualização SQLite.",
		"sqlite.note":             "As bases SQLite são privadas e incluídas nas novas cópias assinadas.",
		"sqlite.restore.new":      "Novo ID do banco",
		"sqlite.confirm.site":     "Confirmar nome do site",
		"sqlite.path":             "Caminho da base de dados",
		"sqlite.path.copy":        "Copiar caminho",
		"sqlite.unavailable":      "Instale primeiro o SQLite em Serviços.",
		"sqlite.remove.warn":      "Eliminar permanentemente. Pare as aplicações, feche as ligações e faça uma cópia. Ficheiros journal ou WAL impedem a eliminação.",
		"sqlite.edit":             "Guardar alteração",
		"sqlite.value":            "Valor",
		"sqlite.edit.unsupported": "Esta célula não é editável (binária, gerada ou superior a 4096 bytes).",
		"sqlite.edit.error":       "Não foi possível guardar. Atualize e tente novamente.",
	} {
		pt[k] = v
	}
}
