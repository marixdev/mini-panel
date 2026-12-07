package web

// English text of the shell of every page: the name, the navigation, the sign-in form and the errors of the first-run page.
func init() {
	for k, v := range map[string]string{
		"app.name":         "Mini Panel",
		"theme.toggle":     "Alternar tema claro/escuro",
		"nav.main":         "Navegação principal",
		"nav.skip":         "Ir para o conteúdo",
		"login.title":      "Entrar",
		"login.wrong":      "Nome de usuário ou senha incorretos.",
		"login.locked":     "Muitas tentativas malsucedidas. Tente novamente em %d segundos.",
		"page.login":       "Entrar",
		"page.setup":       "Configurar o Mini Panel",
		"page.notfound":    "Página não encontrada",
		"setup.err.user":   "Nome de usuário inválido. Use letras minúsculas, números, hifens ou sublinhados, começando com uma letra.",
		"setup.err.short":  "A senha deve ter pelo menos %d caracteres.",
		"setup.err.long":   "A senha é muito longa (máximo de 256 caracteres).",
		"setup.err.match":  "As senhas não coincidem.",
		"setup.err.hash":   "Não foi possível gerar o hash da senha. Tente novamente.",
		"setup.err.nosave": "Não foi possível salvar a conta: o armazenamento de contas não foi configurado.",
		"setup.err.write":  "Não foi possível salvar a conta: %s",
	} {
		pt[k] = v
	}
}
