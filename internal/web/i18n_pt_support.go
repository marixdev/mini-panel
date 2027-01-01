package web

func init() {
	for k, v := range map[string]string{
		"page.support":        "Central de suporte",
		"support.activate":    "Ative o Mini Panel para usar o suporte.",
		"support.unavailable": "Suporte temporariamente indisponível. Tente novamente.",
		"support.staff":       "Equipe de suporte",
		"support.you":         "Você",
		"support.reply":       "Responder",
		"support.privacy":     "Não inclua senhas, chaves privadas ou dados sensíveis de sites.",
		"support.send":        "Enviar",
		"support.new":         "Novo chamado",
		"support.subject":     "Assunto",
		"support.message":     "Descreva o problema",
		"support.tickets":     "Meus chamados",
		"support.empty":       "Nenhum chamado ainda.",
	} {
		pt[k] = v
	}
}
