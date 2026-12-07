package web

// English text of the Logs tab of a website.
func init() {
	for k, v := range map[string]string{
		"tab.logs":        "Logs",
		"log.title":       "Logs do site",
		"log.sub":         "Últimas linhas do log, as mais recentes no final. Somente leitura.",
		"log.kinds":       "Tipo de log",
		"log.kind.access": "Acesso",
		"log.kind.error":  "Erro",
		"log.kind.app":    "Aplicação",
		"log.search":      "Mostrar apenas linhas que contenham",
		"log.search.ph":   "ex.: 404, um endereço IP ou um caminho",
		"log.lines":       "Linhas",
		"log.show":        "Mostrar",
		"log.size":        "Tamanho total do arquivo",
		"log.matched":     "Linhas correspondentes",
		"log.truncated":   "Arquivo grande: pesquisando apenas o final",
		"log.view":        "Conteúdo do log",
		"log.missing":     "Ainda não há log em %s. Ele é criado quando o site recebe a primeira requisição.",
		"log.empty":       "O log está vazio.",
		"log.nomatch":     "Nenhuma linha correspondente no final deste log.",
		"log.hint":        "Os logs de acesso registram requisições; os logs de erro registram erros do nginx. Os logs de aplicações Node e Python vêm do serviço do site. Os logs são rotacionados diariamente e 14 cópias são mantidas.",
		"log.err.query":   "Texto de pesquisa inválido; o filtro não foi aplicado.",
	} {
		pt[k] = v
	}
}
