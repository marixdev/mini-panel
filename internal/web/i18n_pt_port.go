package web

// English text of the service ports card on the firewall page.
func init() {
	for k, v := range map[string]string{
		"port.title":           "Portas dos serviços",
		"port.sub":             "Mova o SSH, o painel, o phpMyAdmin ou o webmail para outra porta. O firewall e o fail2ban acompanham a alteração.",
		"port.col.svc":         "Serviço",
		"port.col.now":         "Porta atual",
		"port.col.new":         "Nova porta",
		"port.svc.ssh":         "SSH",
		"port.svc.panel":       "Painel",
		"port.svc.pma":         "phpMyAdmin",
		"port.svc.webmail":     "Webmail",
		"port.none":            "Não instalado",
		"port.pma.none":        "Instale primeiro o phpMyAdmin na página Serviços.",
		"port.webmail.none":    "Disponível depois que o painel for instalado.",
		"port.webmail.off":     "(usada quando o webmail for ativado)",
		"port.busy":            "Conclua primeiro a alteração acima.",
		"port.change":          "Alterar",
		"port.cancel":          "Cancelar e manter a porta antiga",
		"port.open":            "Abrir o painel na porta %d",
		"port.wait.ssh":        "O SSH agora escuta na porta %s e também na %s.",
		"port.wait.ssh.d":      "Abra uma nova sessão SSH na porta %s. Quando funcionar, feche a porta antiga. As sessões abertas continuam abertas. Se nada for feito, apenas a porta antiga será restaurada após 10 minutos.",
		"port.finish.ssh":      "Funciona, fechar %s",
		"port.wait.panel":      "O painel agora responde na porta %d e também na %d.",
		"port.wait.panel.go":   "Abra o painel na nova porta e conclua a alteração por lá. O navegador avisará mais uma vez sobre o certificado se ele for autoassinado. Se nada for feito, apenas a porta antiga será restaurada após 10 minutos.",
		"port.wait.panel.here": "Você abriu esta página na nova porta, então ela funciona. Feche a porta antiga para concluir.",
		"port.finish.panel":    "Fechar a porta %d",
		"port.hint.two":        "O SSH e o painel mudam em duas etapas: a nova porta é aberta ao lado da antiga, e a antiga só é fechada depois que você confirmar que a nova funciona.",
		"port.hint.provider":   "Se o seu provedor tiver um firewall próprio (grupo de segurança), abra a nova porta nele primeiro. O painel não consegue alterá-lo.",
		"port.hint.detect":     "A porta SSH é detectada a partir do sshd, inclusive quando o provedor definiu uma porta diferente de 22. O terminal e o gerenciador de arquivos sempre usam a porta detectada.",
		"port.fail":            "Porta não alterada",
		"port.err.bad":         "Porta inválida: %s.",
		"port.err.svc":         "Serviço desconhecido.",
		"port.err.waiting":     "Outra alteração de porta ainda não foi concluída. Conclua ou cancele-a primeiro.",
		"act.port.set":         "Alterar a porta de %s para %d",
		"act.port.finish":      "Concluir a alteração da porta de %s",
		"act.port.cancel":      "Cancelar a alteração da porta de %s",
	} {
		pt[k] = v
	}
}
