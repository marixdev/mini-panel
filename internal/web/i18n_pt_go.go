package web

func init() {
	for k, v := range map[string]string{
		"kind.go":      "Go / binário Linux",
		"new.desc.go":  "Execute um aplicativo HTTP compilado para Linux, em Go ou outra linguagem, como serviço do site.",
		"new.go.entry": "Caminho do executável na raiz do site. O aplicativo escuta em 127.0.0.1 na porta informada pela variável PORT.",
		"go.run.hint":  "Envie o executável pelo gerenciador de arquivos, conceda permissão de execução à conta do site e aplique a configuração.",
	} {
		pt[k] = v
	}
}
