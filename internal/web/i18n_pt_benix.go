package web

func init() {
	for k, v := range map[string]string{
		"kind.go":      "Go / binário Linux",
		"new.desc.go":  "Execute um aplicativo HTTP compilado para Linux, em Go ou outra linguagem, como serviço do site.",
		"new.go.entry": "Caminho do executável na raiz do site. O aplicativo escuta em 127.0.0.1 na porta informada pela variável PORT.",
		"go.run.hint":  "Envie o executável pelo gerenciador de arquivos, conceda permissão de execução à conta do site e aplique a configuração.",
		"page.benix":   "Benix",
		"benix.intro":  "Instale o Benix %s pelo GitHub. O site e a API usam o mesmo domínio.",
		"benix.deploy": "Implantar Benix",
		"benix.apply":  "Aplicar e reiniciar",
		"benix.empty":  "Nenhum site Benix foi configurado.",
		"benix.dns":    "Aponte o domínio para este servidor e emita um certificado na aba SSL do site.",
	} {
		pt[k] = v
	}
}
