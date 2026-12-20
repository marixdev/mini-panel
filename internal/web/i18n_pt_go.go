package web

func init() {
	for k, v := range map[string]string{
		"kind.change":      "Alterar tipo de site",
		"kind.target":      "Novo tipo de site",
		"kind.configure":   "Configurar",
		"kind.change.hint": "Prepare os arquivos da aplicação. Ao sair do tipo estático, a implantação automática é pausada.",
		"kind.change.port": "Deixe em branco para usar o socket padrão ou uma porta automática.",

		"kind.go":      "Go / binário Linux",
		"new.desc.go":  "Execute um aplicativo HTTP compilado para Linux, em Go ou outra linguagem, como serviço do site.",
		"new.go.entry": "Caminho do executável na raiz do site. O aplicativo escuta em 127.0.0.1 na porta informada pela variável PORT.",
		"go.run.hint":  "Envie o executável pelo gerenciador de arquivos, conceda permissão de execução à conta do site e aplique a configuração.",
	} {
		pt[k] = v
	}
}
