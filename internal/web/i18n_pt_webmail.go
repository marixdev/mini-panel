package web

// English text of the web mail card of a website.
func init() {
	for k, v := range map[string]string{
		"act.webmail":  "Alterar webmail do site %s",
		"wm.title":     "Webmail neste domínio",
		"wm.sub":       "Leia e envie e-mails no caminho /webmail/ deste site. Não é necessário outro domínio nem certificado. Também funciona em subdomínios.",
		"wm.on":        "Ativado",
		"wm.off":       "Desativado",
		"wm.btn.on":    "Ativar webmail",
		"wm.btn.off":   "Desativar webmail",
		"wm.note":      "Entre com seu endereço de e-mail completo e a senha da caixa de correio em qualquer domínio. O webmail compartilha a origem do site: vulnerabilidades no site podem expor e-mails a um invasor. Ative apenas em sites confiáveis.",
		"wm.needs.ssl": "Ative primeiro o SSL para este site; senhas não devem ser digitadas em uma conexão insegura.",
		"wm.custom":    "Este site usa um vHost personalizado. Adicione a configuração de /webmail/ manualmente.",
		"wm.err.ssl":   "Ative primeiro o SSL: o webmail exige HTTPS.",
		"wm.err.off":   "Ative primeiro o servidor de e-mail e o webmail na página E-mail.",
		"wm.err.old":   "A versão instalada do webmail não suporta /webmail/. Desative e reative o webmail na página E-mail para atualizar.",
	} {
		pt[k] = v
	}
}
