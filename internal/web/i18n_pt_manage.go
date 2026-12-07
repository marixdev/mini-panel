package web

// English text of the site list button and the cards at the end of the Overview tab.
func init() {
	for k, v := range map[string]string{
		"sites.manage": "Gerenciar",
		"ov.del.title": "Excluir site",
		"ov.del.d":     "Exclui permanentemente os arquivos, bancos de dados, conta do sistema e configuração deste site. Esta ação não pode ser desfeita.",
		"ov.del.btn":   "Excluir site",
		"ps.title":     "Aceleração do site",
		"ps.sub":       "Minifica HTML, CSS e JS automaticamente e otimiza imagens no servidor para páginas mais rápidas, sem alterar seu código.",
		"ps.on":        "Ativada",
		"ps.off":       "Desativada",
		"ps.gzip":      "Minificar e compactar HTML, CSS e JS antes de enviar ao navegador",
		"ps.cache":     "Otimizar e converter imagens (PNG→JPEG/WebP) para reduzir o tamanho",
		"ps.btn.on":    "Ativar aceleração",
		"ps.btn.off":   "Desativar aceleração",
		"ps.note":      "Os arquivos otimizados ficam em cache. A primeira requisição pode ser mais lenta; as seguintes são mais rápidas.",
		"ps.custom":    "Este site usa uma configuração personalizada do nginx na aba vHost. Adicione as diretivas do pagespeed lá ou restaure a configuração padrão.",
		"act.speed":    "Alterar as configurações de aceleração do site %s",
	} {
		pt[k] = v
	}
}
