package web

func init() {
	for k, v := range map[string]string{
		"kind.go":           "Go / binário Linux",
		"new.desc.go":       "Execute um aplicativo HTTP compilado para Linux, em Go ou outra linguagem, como serviço do site.",
		"new.go.entry":      "Caminho do executável na raiz do site. O aplicativo escuta em 127.0.0.1 na porta informada pela variável PORT.",
		"go.run.hint":       "Envie o executável pelo gerenciador de arquivos, conceda permissão de execução à conta do site e aplique a configuração.",
		"page.benix":        "Benix",
		"benix.intro":       "Instale o Benix %s pelo GitHub. O site e a API usam o mesmo domínio.",
		"benix.deploy":      "Implantar Benix",
		"benix.apply":       "Aplicar e reiniciar",
		"benix.empty":       "Nenhum site Benix foi configurado.",
		"benix.dns":         "Aponte o domínio para este servidor e emita um certificado na aba SSL do site.",
		"benix.benchmark":   "Teste de desempenho do VPS",
		"benix.local":       "Meça a CPU, a memória e o disco deste VPS. O resultado fica nesta sessão por 30 minutos, a menos que você o publique.",
		"benix.running":     "Teste em execução. A página é atualizada automaticamente.",
		"benix.disk":        "Desempenho do disco",
		"benix.average":     "Média",
		"benix.round":       "Teste %d",
		"benix.seq.write":   "Gravação sequencial",
		"benix.seq.read":    "Leitura sequencial",
		"benix.latency":     "Latência",
		"benix.block":       "Tamanho do bloco",
		"benix.read.iops":   "IOPS de leitura",
		"benix.write.iops":  "IOPS de gravação",
		"benix.read.bw":     "Taxa de leitura",
		"benix.write.bw":    "Taxa de gravação",
		"benix.network":     "Velocidade de rede",
		"benix.endpoint":    "Servidor de teste",
		"benix.download":    "Download",
		"benix.upload":      "Upload",
		"benix.run":         "Executar teste",
		"benix.metric":      "Métrica",
		"benix.value":       "Resultado",
		"benix.public":      "Ver relatório público",
		"benix.publish":     "Publicar resultado",
		"benix.needs.https": "Implante o Benix e ative HTTPS para publicar este resultado.",
		"benix.expired":     "O resultado expirou, foi substituído ou está sendo publicado.",
	} {
		pt[k] = v
	}
}
