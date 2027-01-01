package web

func init() {
	for k, v := range map[string]string{
		"page.activation":         "Ativar Mini Panel",
		"activation.description":  "Vincule este VPS à sua conta Mini Panel Community.",
		"activation.active":       "Ativado",
		"activation.servers":      "Meus servidores",
		"activation.instructions": "Copie o código, confirme na sua conta Community e verifique a ativação.",
		"activation.link":         "Abrir ativação Community",
		"activation.poll":         "Verificar ativação",
		"activation.privacy":      "Apenas o sistema operacional e um identificador protegido do IP do servidor são usados. Senhas locais e dados de sites não são enviados.",
		"activation.begin":        "Iniciar ativação gratuita",
		"activation.unavailable":  "Ativação temporariamente indisponível. Tente novamente.",
		"activation.expired":      "O código de ativação expirou. Comece novamente.",
	} {
		pt[k] = v
	}
}
