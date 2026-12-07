package web

// English text of the page that adds the DNS records of a mail domain to Cloudflare.
func init() {
	for k, v := range map[string]string{
		"page.emailcf":          "Adicionar DNS pelo Cloudflare",
		"act.mail.cf":           "Adicionar ao Cloudflare os registros DNS do domínio de e-mail %s",
		"mail.cf.btn":           "Adicionar DNS pelo Cloudflare",
		"mail.cf.back":          "Voltar para E-mail",
		"mail.cf.title":         "Adicionar registros DNS ao Cloudflare",
		"mail.cf.sub":           "O domínio %s usa servidores de nomes do Cloudflare. O painel pode adicionar os registros abaixo para você.",
		"mail.cf.recs":          "Registros a adicionar",
		"mail.cf.hostnote":      "Se o hostname de e-mail %s não tiver registro A e este servidor tiver IP público, um registro A sem proxy também será adicionado. Os registros existentes são mantidos.",
		"mail.cf.token.title":   "Permitir que o painel edite o DNS deste domínio",
		"mail.cf.step1.a":       "Abra a página de criação de token de API do Cloudflare:",
		"mail.cf.step2":         "Escolha Criar token e depois o modelo Editar DNS da zona.",
		"mail.cf.step3":         "Em Recursos da zona, selecione a zona %s. Permissões necessárias: Zone · DNS · Edit e Zone · Zone · Read.",
		"mail.cf.step4":         "Crie o token e cole-o abaixo. Exclua-o no Cloudflare após o uso.",
		"mail.cf.token":         "Token de API",
		"mail.cf.token.hint":    "Usado apenas nesta operação e nunca armazenado no servidor.",
		"mail.cf.add":           "Adicionar registros",
		"mail.cf.zone":          "Zona: %s",
		"mail.cf.st.added":      "Adicionado",
		"mail.cf.st.exists":     "Já existe",
		"mail.cf.st.conflict":   "Conflita com registro existente",
		"mail.cf.st.failed":     "Falhou",
		"mail.cf.nohostip":      "Nenhum IP público detectado; o registro A de %s não foi adicionado. Adicione-o manualmente.",
		"mail.cf.conflict":      "Um registro existente entra em conflito. O painel não o sobrescreve nem o exclui. Revise e altere manualmente no Cloudflare.",
		"mail.cf.err.token":     "Token de API inválido. Use de 20 a 128 letras, números, sublinhados ou hifens.",
		"mail.cf.err.nodomain":  "Este domínio não foi adicionado ao servidor de e-mail.",
		"mail.cf.err.badtoken":  "O Cloudflare rejeitou este token de API. Verifique o token.",
		"mail.cf.err.noperm":    "Permissões do token insuficientes. Conceda Zone · DNS · Edit e Zone · Zone · Read para a zona correta.",
		"mail.cf.err.nozone":    "O token não pode acessar uma zona deste domínio. Selecione a zona correta ao criá-lo.",
		"mail.cf.err.ratelimit": "Limite de requisições do Cloudflare atingido. Tente novamente em um minuto.",
		"mail.cf.err.network":   "Não foi possível conectar ao Cloudflare a partir deste servidor.",
		"mail.cf.err.off":       "Ative o servidor de e-mail primeiro.",
	} {
		pt[k] = v
	}
}
