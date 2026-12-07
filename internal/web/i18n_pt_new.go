package web

// English text of the "add a website" flow.
func init() {
	for k, v := range map[string]string{
		"page.sitenew":     "Adicionar site",
		"sites.new":        "Adicionar site",
		"new.title":        "Adicionar site",
		"new.sub":          "Escolha o tipo de site a ser criado.",
		"new.back":         "Voltar",
		"new.create":       "Criar site",
		"new.desc.php":     "Um site PHP, como WordPress ou Laravel. Cada site tem seu próprio pool de processos PHP.",
		"new.desc.python":  "Uma aplicação Python (Flask, Django, FastAPI…) executada como serviço em seu próprio ambiente virtual, com o nginx encaminhando as requisições para ela.",
		"new.desc.node":    "Uma aplicação Node.js executada como serviço dedicado, com o nginx encaminhando as requisições para ela.",
		"new.desc.static":  "Serve arquivos HTML, CSS e imagens já existentes.",
		"new.desc.proxy":   "Encaminha todas as requisições para outro endereço, como uma aplicação em outro servidor.",
		"f.hosts.hint":     "Um domínio, por exemplo example.com. Configure o www depois na Visão geral e emita um certificado na aba SSL.",
		"f.user":           "Conta do site",
		"f.user.hint":      "A conta principal de SSH/SFTP deste site. Preenchida a partir do domínio; você pode alterá-la.",
		"f.password":       "Senha da conta",
		"f.password.hint":  "Usada para SSH/SFTP. Após a criação, aparece apenas uma vez na página de resultado: salve-a.",
		"f.password.gen":   "Gerar nova senha",
		"f.password.empty": "Deixe em branco para gerar automaticamente",
		"res.access":       "Acesso SSH/SFTP\n  servidor: %s\n  usuário:  %s\n  senha:    %s",
		"err.password":     "Senha inválida: use de 12 a 64 caracteres, sem espaços, aspas, barras invertidas ou crases.",
		"err.sitename":     "Não foi possível obter um nome de site a partir do domínio. Verifique o domínio.",
		"err.kind":         "Tipo de site inválido.",
		"err.nohosts":      "Informe pelo menos um domínio.",
		"err.userreserved": "O nome de conta %q é reservado pelo sistema. Escolha outro.",
		"err.userexists":   "A conta %q já existe neste servidor. Escolha outra.",
		"err.userused":     "A conta %q já é usada pelo site %q. Escolha outra.",
		"err.siteused":     "Já existe um site chamado %q.",
		"err.phpmissing":   "O PHP %q não está instalado. Instale com: mpn plan -php <version> -apply",
		"err.nodemissing":  "O Node.js %q não está instalado. Instale com: mpn plan -node <version> -apply",
		"new.nophp":        "Nenhuma versão do PHP instalada. Instale com: mpn plan -php 8.4 -apply",
		"new.nonode":       "Nenhuma versão do Node.js instalada. Instale com: mpn plan -node 22 -apply",
		"err.exitstatus":   "O comando falhou. Veja os detalhes do resultado abaixo.",
	} {
		pt[k] = v
	}
}
