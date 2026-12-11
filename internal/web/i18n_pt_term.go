package web

// English text of the terminal.
func init() {
	for k, v := range map[string]string{
		"tab.terminal":              "Terminal",
		"term.hint":                 "Conectado como a conta do site. O painel não armazena o que você digita ou vê aqui.",
		"term.connecting":           "Conectando…",
		"term.connected":            "Conectado",
		"term.closed":               "Sessão encerrada",
		"term.failed":               "Falha na conexão",
		"term.off":                  "Primeiro ative o acesso SSH/SFTP para este site na aba",
		"term.loginfail":            "Não foi possível entrar como a conta do site. Verifique a chave do painel na aba SSH/SFTP.",
		"term.toomany":              "Há terminais demais abertos. Feche alguns e tente novamente.",
		"term.snippets":             "Comandos salvos",
		"term.snippets.hint":        "Salvos neste navegador para este site e esta conta. Insira no prompt, revise a linha e pressione Enter.",
		"term.snippets.insert":      "Inserir no terminal",
		"term.snippets.invalid":     "Digite um nome e um comando de uma linha sem caracteres de controle.",
		"term.snippets.unavailable": "Não foi possível ler ou salvar os comandos neste navegador.",
	} {
		pt[k] = v
	}
}
