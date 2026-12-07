package web

// English text of the certificate card of the security page: the certificate of the panel and of the database browser, which share one.
func init() {
	for k, v := range map[string]string{
		"psl.title":            "Certificado SSL do painel",
		"psl.sub":              "O painel e o phpMyAdmin compartilham um certificado, eliminando os avisos do navegador em ambas as portas quando acessados pelo domínio.",
		"psl.mode.selfsigned":  "Autoassinado",
		"psl.mode.letsencrypt": "Let's Encrypt",
		"psl.mode.custom":      "Certificado personalizado",
		"psl.selfsigned.d":     "O painel usa um certificado autoassinado, o que causa avisos no navegador. Aponte um domínio para este servidor e emita um certificado abaixo.",
		"psl.domain":           "Domínio",
		"psl.urls":             "Endereços de acesso",
		"psl.panel":            "Painel",
		"psl.pma":              "phpMyAdmin",
		"psl.notcover":         "O certificado atual não cobre este domínio.",
		"psl.auto":             "Let's Encrypt, renovado automaticamente 30 dias antes do vencimento usando o timer de renovação dos sites.",
		"psl.manual":           "Certificados personalizados não são renovados automaticamente. Substitua antes do vencimento.",
		"psl.le.title":         "Emitir com Let's Encrypt",
		"psl.le.desc":          "Gratuito. O painel verifica o DNS, abre um bloco de servidor nginx na porta 80 para a validação e instala o certificado para ambas as portas.",
		"psl.le.btn":           "Emitir certificado",
		"psl.le.replace":       "Reemitir",
		"psl.le.hint":          "Aponte o registro A do domínio para %s e libere a porta 80 para a Internet, inclusive no firewall do seu provedor. Use um domínio separado para o painel.",
		"psl.own.title":        "Usar certificado personalizado",
		"psl.own.desc":         "Cole um certificado comprado ou emitido externamente que cubra o domínio acima.",
		"psl.own.btn":          "Instalar certificado",
		"psl.relogin":          "Após a alteração, abra o painel usando o novo domínio e faça login novamente. As sessões estão vinculadas ao endereço original.",
		"psl.off.title":        "Voltar ao certificado autoassinado",
		"psl.off.warn":         "O painel deixará de responder neste domínio. O acesso continuará disponível pelo IP com um certificado autoassinado.",
		"psl.off.btn":          "Usar certificado autoassinado",
		"psl.fail":             "Ação não concluída",
		"psl.err.domain":       "Informe um domínio em minúsculas contendo um ponto, por exemplo panel.example.com. Endereços IP não são compatíveis.",
		"psl.err.nokey":        "Cole a chave privada do certificado.",
		"psl.err.site":         "Este domínio pertence a um site. Use um nome separado para o painel, por exemplo panel.example.com.",
		"psl.err.dns":          "O domínio não aponta para este servidor. Verifique o registro A e tente novamente em alguns minutos.",
		"act.psl.le":           "Emitir certificado Let's Encrypt para o painel",
		"act.psl.custom":       "Instalar certificado personalizado para o painel",
		"act.psl.off":          "Restaurar o certificado autoassinado do painel",
	} {
		pt[k] = v
	}
}
