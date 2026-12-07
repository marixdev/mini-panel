package web

// English text of the vHost tab.
func init() {
	for k, v := range map[string]string{
		"tab.vhost":        "vHost",
		"vh.title":         "Configuração do nginx do site",
		"vh.sub":           "Edite diretamente o bloco server do nginx deste site. O painel executa nginx -t antes de carregá-lo.",
		"vh.custom.badge":  "Configuração personalizada",
		"vh.default.badge": "Gerada pelo painel",
		"vh.custom.warn":   "Este site usa sua configuração personalizada. Alterações de domínio, SSL e redirecionamento são recusadas até que você restaure o padrão. A renovação do Let's Encrypt continua funcionando.",
		"vh.default.hint":  "O painel gera esta configuração a partir do domínio, do SSL e das configurações do site. Salvar alterações muda o site para a sua versão personalizada.",
		"vh.text":          "Configuração",
		"vh.hint":          "Máximo de %d KB. Se nginx -t falhar, a configuração em execução é mantida.",
		"vh.hint.ssl":      "O SSL está ativado: mantenha location /.well-known/acme-challenge/ para que o Let's Encrypt possa renovar o certificado.",
		"vh.save":          "Salvar e aplicar",
		"vh.reset.title":   "Restaurar configuração padrão",
		"vh.reset.warn":    "Sua configuração personalizada será descartada e gerada novamente a partir das configurações atuais. Copie suas edições para outro lugar antes.",
		"vh.reset.btn":     "Restaurar padrão",
		"act.vhost.save":   "Salvar configuração do nginx do site %s",
		"act.vhost.reset":  "Redefinir configuração do nginx do site %s",
		"vh.fail":          "Configuração não salva",
		"vh.err.check":     "Configuração inválida: %s.",
		"vh.err.nginx":     "Não foi possível aplicar. A configuração em execução foi mantida; veja os erros do nginx abaixo.",
		"vh.err.custom":    "Esta operação não está disponível enquanto o site usa uma configuração personalizada do nginx. Restaure o padrão primeiro na aba vHost.",
	} {
		pt[k] = v
	}
}
