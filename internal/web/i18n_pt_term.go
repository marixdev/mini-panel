package web

// English text of the terminal.
func init() {
	for k, v := range map[string]string{
		"tab.terminal":              "Terminal",
		"term.hint":                 "Conectado como a conta do site.",
		"term.connecting":           "Conectando…",
		"term.connected":            "Conectado",
		"term.closed":               "Sessão encerrada",
		"term.failed":               "Falha na conexão",
		"term.off":                  "Primeiro ative o acesso SSH/SFTP para este site na aba",
		"term.loginfail":            "Não foi possível entrar como a conta do site. Verifique a chave do painel na aba SSH/SFTP.",
		"term.toomany":              "Há terminais demais abertos. Feche alguns e tente novamente.",
		"term.snippets":             "Comandos salvos",
		"term.snippets.add":         "Novo comando salvo",
		"term.snippets.insert":      "Inserir no terminal",
		"term.snippets.invalid":     "Digite um nome e um comando de uma linha sem caracteres de controle.",
		"term.snippets.unavailable": "Não foi possível ler ou salvar os comandos no servidor.",
		"site.insights.hint":        "Meça o site com o Google Lighthouse.",
		"site.insights.open":        "Testar desempenho",
		"site.insights.mobile":      "Celular",
		"site.insights.desktop":     "Computador",
		"site.insights.score":       "Pontuação de desempenho",

		"site.insights.error":       "O Google não retornou um relatório.",
		"site.insights.quota":       "A cota do PageSpeed acabou. Use uma chave própria ou abra o Google.",
		"site.insights.key.error":   "Confira a chave da API e as permissões no Google Cloud.",
		"site.insights.audit.error": "O Lighthouse não concluiu a medição.",
		"site.insights.google":      "Abrir PageSpeed Insights no Google",
		"site.insights.key.set":     "Salva",
		"site.dns.hint":             "Conecte um token com Zone Read e DNS Edit nas zonas que você quer gerenciar.",
		"site.dns.error":            "A solicitação à Cloudflare falhou. Verifique o token e o registro.",
		"page.cloudflare-dns":       "Cloudflare DNS",
		"site.dns.legacy":           "Usar conexão existente do site",
		"site.dns.open":             "Abrir zona",
		"site.dns.connect":          "Conectar à Cloudflare",
		"site.dns.disconnect":       "Desconectar",
		"site.dns.add":              "Adicionar registro DNS",
		"site.dns.value":            "Valor",
		"site.dns.priority":         "Prioridade",
		"site.dns.confirm":          "Confirmar exclusão",
		"term.history.notice":       "Os administradores podem consultar comandos Bash por até 72 horas.",
		"term.history":              "Histórico de comandos",
		"term.history.retention":    "Comandos Bash das últimas 72 horas. Horários em UTC.",
		"term.history.empty":        "Nenhum comando registrado.",
		"term.history.error":        "Não foi possível ler o histórico.",
	} {
		pt[k] = v
	}
}
