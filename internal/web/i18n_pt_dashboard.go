package web

func init() {
	for k, v := range map[string]string{
		"page.dashboard":        "Visão geral",
		"ui.operations":         "Operações",
		"ui.protection":         "Proteção",
		"ui.observability":      "Monitoramento",
		"ui.system":             "Sistema",
		"ui.keys":               "Atalhos de teclado",
		"ui.keys.single":        "Ativar atalhos de uma tecla",
		"ui.search":             "Busca rápida",
		"ui.search.placeholder": "Buscar uma página ou um site…",
		"ui.search.empty":       "Nenhum resultado encontrado.",
		"ui.close":              "Fechar",
		"ui.open.source":        "Painel de controle de código aberto",
		"ui.recent":             "Atividade recente",
		"ui.server":             "Informações do servidor",
		"ui.os":                 "Sistema operacional",
		"ui.view.all":           "Ver tudo",
	} {
		pt[k] = v
	}
}
