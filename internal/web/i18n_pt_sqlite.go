package web

func init() {
	for k, v := range map[string]string{
		"sqlite.note":         "Os bancos SQLite ficam fora do diretório web público e são incluídos nos novos backups assinados. A edição pelo navegador ainda não está disponível.",
		"sqlite.restore.new":  "Novo ID do banco",
		"sqlite.confirm.site": "Confirmar nome do site",
	} {
		pt[k] = v
	}
}
