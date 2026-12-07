package web

// English text of the sign-in, first-run and not-found pages.
func init() {
	for k, v := range map[string]string{
		"notfound.description":     "Este endereço não existe ou foi alterado. Verifique a URL ou volte para a página inicial.",
		"setup.description":        "Esta é a única conta usada para entrar no Mini Panel. Escolha seu nome de usuário e sua senha.",
		"setup.password.hint":      "Pelo menos 12 caracteres. Você pode usar uma frase secreta.",
		"login.code.hint":          "Digite o código de 6 dígitos do seu app autenticador.",
		"login.description":        "Use sua conta de administrador para continuar.",
		"notfound.document.title":  "Página não encontrada - Mini Panel",
		"setup.username.hint":      "somente letras minúsculas, números e hífens",
		"setup.submit":             "Criar conta e entrar",
		"notfound.heading":         "Não foi possível encontrar esta página",
		"login.document.title":     "Entrar - Mini Panel",
		"setup.heading":            "Crie sua conta.",
		"foot.cpu":                 "%s CPU",
		"foot.ram":                 "%s RAM",
		"login.heading":            "Entre no seu painel.",
		"setup.document.title":     "Configurar o Mini Panel",
		"notfound.back":            "Voltar",
		"setup.badge":              "CONFIGURAÇÃO INICIAL",
		"login.code.heading":       "Digite seu código de verificação.",
		"setup.password.confirm":   "Confirmar senha",
		"setup.locked":             "Abra esta página com o link de configuração exibido ao final da instalação. Se você não o tem mais, entre no servidor por SSH e execute:",
		"setup.locked.hint":        "O link funciona apenas até a primeira conta ser criada.",
		"notfound.home":            "Ir para a página inicial",
		"auth.username":            "Nome de usuário",
		"auth.password.show.label": "Mostrar senha",
		"auth.skip":                "Ir para o formulário",
		"auth.code":                "Código de verificação",
		"auth.signin":              "Entrar",
		"auth.confirm":             "Confirmar",
		"auth.password":            "Senha",
		"auth.password.show":       "Mostrar",
		"auth.password.hide":       "Ocultar",
		"language.label":           "Idioma",
	} {
		pt[k] = v
	}
}
