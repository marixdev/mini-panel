package web

func init() {
	for k, v := range map[string]string{
		"ioncube.unavailable":  "ionCube indisponível",
		"ioncube.selection":    "PHP continua disponível sem ionCube. Selecione uma versão compatível se seu aplicativo precisar.",
		"ioncube.current":      "ionCube Loader está indisponível para PHP %s.",
		"ioncube.php80":        "Não há carregador compatível com PHP 8.0 no pacote.",
		"ioncube.alpinearm":    "Não há carregador compatível com Alpine ARM64 (musl) no pacote.",
		"ioncube.alpinelegacy": "Não há carregador Alpine compatível com PHP 5.6 ou 7.0 no pacote.",
		"ioncube.elarm":        "O carregador ARM64 antigo é incompatível com SELinux enforcing no EL9/10.",
		"ioncube.noloader":     "O carregador compatível está ausente ou falhou na verificação de execução.",
	} {
		pt[k] = v
	}
}
