package web

func init() {
	for k, v := range map[string]string{
		"alpine.site.local":          "O HTTP do site só pode ser acessado a partir deste servidor (loopback).",
		"alpine.ssh.local":           "SSH/SFTP só pode ser acessado a partir deste servidor. Para acesso remoto a arquivos, use o gerenciador de arquivos ou o terminal do painel.",
		"alpine.backup.note":         "Backups locais diários estão disponíveis a partir de 512 MiB de RAM; perfis menores usam backups manuais. A restauração sobrescreve arquivos e tabelas arquivados, mas mantém arquivos novos não relacionados.",
		"alpine.ssl.local":           "Somente certificados personalizados estão disponíveis. HTTPS só pode ser acessado deste servidor; emissão e renovação automáticas não estão disponíveis.",
		"alpine.website.unsupported": "O tipo de site, versão do PHP ou aplicativo selecionado não é compatível. Os aplicativos PHP no Alpine requerem PHP 8.3–8.5 nativo.",
		"alpine.webmail.local":       "O Webmail escuta apenas na interface local. Use um túnel SSH ou desative-o e volte a ativá-lo com acesso público.",
		"alpine.webmail.public":      "Permitir acesso remoto ao Webmail (porta HTTPS; deve ser permitida pelo firewall do servidor e do provedor)",
		"alpine.runtime.title":       "Ambientes de execução",
	} {
		pt[k] = v
	}
}
