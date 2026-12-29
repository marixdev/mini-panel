package web

func init() {
	for k, v := range map[string]string{
		"action.group.site_extensions": "Alterar extensões PHP",
		"page.action2fa":               "Confirmar ação",
		"action.title":                 "Proteção de ações",
		"action.scope":                 "Escopo de proteção",
		"action.login":                 "Somente login",
		"action.advanced":              "Login e ações selecionadas",
		"action.choose":                "Ações protegidas",
		"action.scopehint":             "Escolha as operações que exigem um novo código. As permissões existentes continuam válidas.",
		"action.fresh":                 "Use um código novo. Códigos já usados não podem ser reutilizados.",
		"action.save":                  "Salvar proteção",
		"action.saved":                 "Proteção salva",
		"action.invalid":               "Escolha um escopo válido e pelo menos uma ação.",
		"action.expired":               "A confirmação expirou ou é inválida. Inicie a ação novamente.",
		"action.locked":                "Muitas tentativas ou ações pendentes. Tente mais tarde.",
		"action.wrong":                 "Código inválido ou já utilizado. Aguarde o próximo código.",
		"action.confirmhint":           "Revise a operação antes de digitar o código. A confirmação expira em dois minutos.",
		"action.confirm":               "Verificar e continuar",
		"action.group.site_create":     "Criar sites",
		"action.group.site_delete":     "Excluir sites",
		"action.group.site_kind":       "Alterar tipo de site",
		"action.group.db_delete":       "Excluir bancos de dados",
		"action.group.db_password":     "Alterar senhas de bancos de dados",
		"action.group.backup_restore":  "Restaurar backups",
		"action.group.vhost":           "Editar configuração do Nginx",
		"action.group.terminal":        "Abrir terminal",
		"action.group.ssh":             "Gerenciar acesso SSH/SFTP",
		"action.group.users":           "Gerenciar contas e permissões",
		"action.group.password":        "Alterar senha da conta",
		"action.group.security":        "Alterar configurações de segurança",
		"action.group.services":        "Gerenciar serviços",
		"action.group.update":          "Atualizar Mini Panel",
		"action.group.uninstall":       "Desinstalar Mini Panel",
	} {
		pt[k] = v
	}
}
