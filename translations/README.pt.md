<p align="center"><img src="../logo.svg" alt="Mini Panel" width="72"></p>

<h1 align="center">Mini Panel</h1>

<p align="center">
Painel de controle de hospedagem leve para VPS pequenas, escrito em Go. Um único binário, que roda bem em uma máquina com 1 vCPU / 256 MiB de RAM.<br>
<a href="https://mpanel.biz">mpanel.biz</a> · <a href="https://mpanel.biz/install/">Instalação</a> · <a href="https://github.com/marixdev/mini-panel/releases">Versões</a> · <a href="https://demo.mpanel.biz">Demo</a> · <a href="https://t.me/minipanelbiz">Telegram</a>
</p>

<p align="center"><a href="../README.md">English</a> · <a href="README.vi.md">Tiếng Việt</a> · <a href="README.zh.md">简体中文</a> · <a href="README.ja.md">日本語</a> · <a href="README.ko.md">한국어</a> · <a href="README.de.md">Deutsch</a> · <a href="README.fr.md">Français</a> · <a href="README.es.md">Español</a> · <b>Português (Brasil)</b> · <a href="README.id.md">Bahasa Indonesia</a> · <a href="README.ru.md">Русский</a> · <a href="README.tr.md">Türkçe</a> · <a href="README.th.md">ไทย</a> · <a href="README.fil.md">Filipino</a></p>

---

## Instalação

Entre na VPS como root e execute:

```sh
curl -fsSL https://mpanel.biz/install.sh | sh
```

O instalador verifica a assinatura minisign de SHA256SUMS e o checksum do programa. PHP, Node.js e bancos são opcionais.

Nginx 1.30.9 em todas as famílias. PageSpeed no Debian/Ubuntu, EL e Alpine amd64/arm64 com o perfil de memória completo (512 MiB nominais ou mais); ModSecurity opcional. Mantenha SELinux enforcing.

Ao terminar, abra o link de configuração que ele mostra (`https://<IP>:2610/setup?t=…`) para criar a conta de administrador. O link tem uma chave de uso único e funciona até que a conta exista. O comando `mpn web setup-link` mostra o link novamente.

Opções: `MPN_VERSION=1.0.2` instala uma versão fixa, `MPN_PANEL_PORT=2610` altera a porta do painel.

**Sistemas operacionais:** Ubuntu 22.04, 24.04, 26.04, Debian 12, 13, e AlmaLinux, Rocky Linux, CentOS Stream 9, 10, em x86_64 ou arm64 (aarch64). Na família RHEL, o SELinux continua ativado e o firewalld é desativado (o painel gerencia o firewall com nftables).


## Suporte e limites de 1.5.0

- RAM mínima de 256 MiB; 512 MiB recomendados. Em 256 MiB: sites estáticos, proxy reverso, PHP e CLI SQLite; gerenciamento de bancos, serviços pesados e apps em segundo plano ficam ocultos. 128 MiB sem suporte oficial.
- Alpine Linux 3.25 (amd64/arm64) usa OpenRC e pacotes musl nativos. HTTPS do painel fixo em 2610; publicação web (80/443) ativa por padrão, SSH/SFTP separado. MySQL indisponível no Alpine; MariaDB, PostgreSQL e Valkey (protocolo Redis) no perfil completo.
- Correção da detecção de RAM no systemd: limites por processo não ocultam mais recursos indevidamente.
- Nginx 1.30.9 em todas as famílias. PageSpeed no Debian/Ubuntu, EL e Alpine amd64/arm64 com o perfil de memória completo (512 MiB nominais ou mais); ModSecurity opcional. Mantenha SELinux enforcing.
- PHP 5.6, 7.0–7.4, 8.0–8.5 e Node.js 18/20/22/24/26; versões antigas só por compatibilidade. Visão geral do site → extensões PHP: alternância por site; ionCube preparado se compatível e desligado até ativação. Módulos embutidos ou indisponíveis não podem ser alternados.
- SQLite opcional, sem daemon. Instale em Serviços; no perfil completo, Site → Bancos de dados cria, exclui e gerencia arquivos privados fora da raiz web. Editar linhas/tabelas, importar/exportar JSON, CSV e SQL INSERT literal (100 linhas / 64 KiB por importação, exportação paginada). Sem SQL arbitrário ou dump completo; use backups assinados para recuperação integral.
- Configurações de conta: TOTP só no login ou nas ações sensíveis escolhidas, alteráveis depois. Papéis delegados não são reutilizados após recriação. Configuração nginx bruta só para administrador global. Tickets do navegador de BD têm escopo e expiração.
- Backups incluem snapshots SQLite consistentes com WAL; restauração não sobrescreve ID existente. No Alpine, DNS Agent usa OpenRC separado; DNS autoritativo requer TCP e UDP 53.

- Alpine 3.25: execute `apk add curl` se necessário. Os sites são públicos por padrão em IPv4 e IPv6 (80/443); libere essas portas no firewall do provedor. A porta do painel é fixa em 2610. Faça backup antes de atualizar; reverter o binário não restaura todos os dados. Alpine permite desinstalar o Mini Panel pela página de atualização ou com `mpn uninstall`, com backup opcional dos sites antes da remoção. Exporte e-mail e DNS separadamente.
- Serviços em segundo plano do systemd, vHosts brutos e instruções de log systemd se aplicam a Debian/Ubuntu e EL, não Alpine. Use os logs disponíveis do site no Alpine. Somente administradores globais podem editar vHosts brutos.
- O perfil completo Alpine (512 MiB nominais ou mais) suporta o gerenciador WordPress e aplicativos PHP com um clique em Nginx ou Apache híbrido, com PHP nativo ou compilado conforme os mínimos (WordPress ≥7.4; Laravel/Yii ≥8.2; CodeIgniter/CakePHP ≥8.2; phpBB ≥7.2). PHP 8.1/8.2 usam intl verificado quando necessário. Recomenda-se 1 GiB para Composer. PHP antigo é apenas para compatibilidade; as verificações de segurança não são ignoradas. SSH/SFTP é habilitado por site.

[ionCube](https://github.com/marixdev/mini-panel/blob/main/docs/ioncube-compatibility.md)


## Recursos

- **Sites:** PHP 5.6 e de 7.0 a 8.5 (um pool PHP-FPM por site), Node.js de 18 a 24, Python, sites estáticos e proxies reversos. Cada site tem sua própria conta de sistema, domínio, SSH/SFTP, gerenciador de arquivos, terminal web, cron, logs e um vHost editável (verificado com `nginx -t` antes de ser carregado).
- **Instalador de aplicações:** WordPress, Laravel, CodeIgniter 4, CakePHP, Yii 2, além de um gerenciador de WordPress (atualizações, plugins, temas).
- **SSL:** Let's Encrypt com verificação de DNS antes e renovação automática, certificados próprios, geração de CSR. O painel também tem seu próprio certificado.
- **Bancos de dados:** MariaDB ou MySQL, um usuário por banco, phpMyAdmin que entra com uma conta temporária.
- **E-mail** (desativado por padrão): Postfix, Dovecot, OpenDKIM. Domínios, caixas de correio e aliases são gerenciados dentro de cada site, com registros MX/SPF/DKIM/DMARC prontos para serem adicionados direto no Cloudflare. O webmail [mpn-mail](https://github.com/marixdev/mpn-mail) é desligado quando ninguém o usa.

  Abra **Site → E-mail**. O formulário de nova caixa começa com uma senha gerada, que você pode trocar. Para criar até 50 caixas de uma vez, envie um CSV em UTF-8, uma planilha Excel `.xlsx` ou um TXT em UTF-8 (máximo de 256 KiB). O CSV e a primeira planilha do Excel usam a ordem `address,password,quota_mb`. O TXT tem um endereço por linha. Use endereços completos do domínio de e-mail do site ou nomes locais como `support`. Deixe a senha em branco para gerar uma. Copie as senhas geradas no resultado antes de sair da página.
- **Backups:** diários, 7 mantidos, restauração pela interface, cópia externa via rclone para Google Drive, S3 (Cloudflare R2, AWS, Wasabi), Backblaze B2, SFTP, WebDAV ou FTP. Cada MANIFEST é assinado com a chave da própria máquina.
- **Segurança:** firewall nftables que não pode bloquear o SSH nem a porta do painel, ModSecurity com OWASP CRS, fail2ban, login em duas etapas (TOTP), endereços reais dos visitantes atrás do Cloudflare.
- **Monitoramento:** CPU, memória, carga, rede, disco e status dos serviços nas últimas 24 horas.
- **Atualizações:** pela opção **Atualizar** no menu principal ou com `mpn update -apply`. Uma versão só é instalada se a assinatura bater com a chave embutida no programa.
- **Interface** em 14 idiomas (inglês, vietnamita, chinês simplificado, japonês, coreano, alemão, francês, espanhol, português do Brasil, indonésio, russo, turco, tailandês, filipino), nos modos claro e escuro.

## Como funciona

- O `mpn web` serve a interface como um usuário sem privilégios de root. Ele escuta no socket Unix `/run/mpn-web/web.sock`, que o systemd mantém e que só o nginx e o phpMyAdmin podem abrir, e fica atrás do nginx com TLS.
- Os apps de Node.js e Python escutam em um socket Unix próprio (`/run/mpn-app/<site>/app.sock`, caminho em `SOCKET` e `PORT`), que só o nginx consegue acessar. Na família RHEL, eles escutam em uma porta de `127.0.0.1`.
- O `mpn root` é um auxiliar que roda como root. Ele escuta em um socket Unix e aceita apenas uma lista fixa de operações. Cada valor é validado de novo antes de virar argumento de linha de comando, e nenhum shell é usado.
- Senhas, chaves privadas e certificados trafegam pela entrada padrão, nunca em argumentos, logs ou no banco de dados.
- Cada alteração na máquina é um plano de etapas. Por padrão ele só é exibido, e é executado com `-apply`. Se o `nginx -t` ou uma etapa falhar, os arquivos antigos são restaurados.
- O nginx é fixado na versão 1.30.9 em todos os sistemas operacionais (vindo do nginx.org, travado com `apt-mark hold` ou `dnf versionlock`), então `apt upgrade` ou `dnf upgrade` não quebram os módulos compilados para essa versão ([mpn-packages](https://github.com/marixdev/mpn-packages)). Cada download é comparado com um SHA-256 escrito no código-fonte, e as versões do Node.js também precisam trazer uma assinatura válida de um responsável por lançamentos do Node.js.
- Os dados do painel ficam em SQLite, `/var/lib/mpn/mpn.db`, modo 0600.

## Repositórios complementares

O painel baixa estes componentes das suas versões publicadas e confere o SHA-256 fixado no código-fonte:

| Repositório | Usado pelo painel para | Fixado em |
|---|---|---|
| [marixdev/mpn-mail](https://github.com/marixdev/mpn-mail) | Webmail em `/webmail/` (um lilmail personalizado) | `internal/mail/webmail.go` |
| [marixdev/mpn-packages](https://github.com/marixdev/mpn-packages) | Módulos PageSpeed e ModSecurity compilados para o nginx 1.30.9; PHP 5.6 e de 7.0 a 7.3, e o OWASP CRS para AlmaLinux, Rocky Linux, CentOS Stream | `internal/installer/nginx.go`, `internal/installer/el.go` |

## Linha de comando

```
mpn version | update | tune | plan | site | db | backup | cron | firewall | security | panel | cloud | app | wp | mail | services | root | web
```

Adicione `-h` depois de um subcomando para ver as opções dele. Comandos que alteram a máquina só mostram o que fariam, a menos que você use `-apply`. Esqueceu a senha: `mpn web passwd`. Perdeu o aplicativo autenticador: `mpn web 2fa-off`.

| O quê | Onde |
|---|---|
| Binário | `/usr/local/bin/mpn`, e `/usr/local/bin/mpn-cloud` (o mesmo programa com rclone, para cópias externas) |
| Banco de dados do painel | `/var/lib/mpn/mpn.db` |
| Certificados de cada site | `/etc/mpn/certs/<site>/` |
| Logs do nginx de cada site | `/var/log/mpn/sites/<site>/` |
| Backups | `/var/backups/mpn/<site>/<time>/` |
| Chave de assinatura dos backups | `/etc/mpn/backup.key` |
| Serviços | `mpn-root`, `mpn-web.socket`, `mpn-web`, `mpn-renew.timer`, `mpn-backup.timer` |

## Compilando a partir do código-fonte

Requer Go 1.27 ou mais recente:

```sh
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -o mpn ./cmd/mpn
```

Rode os testes com `go test ./...`. A CI executa gofmt, vet, os testes e o govulncheck a cada push ([ci.yml](../.github/workflows/ci.yml)). As versões são compiladas e assinadas pelo GitHub Actions quando uma tag `v*` é enviada ([release.yml](../.github/workflows/release.yml)); as notas de versão vêm da seção daquela versão no [CHANGELOG.md](../CHANGELOG.md). Depois de editar os templates em `internal/web`, recompile o CSS com o Tailwind v4: `tailwindcss -i assets/input.css -o assets/app.css --minify`. O editor CodeMirror é compilado em `tools/editor`.

## Licença

O Mini Panel é distribuído sob a [GNU General Public License v3.0](../LICENSE). As bibliotecas de terceiros e suas licenças estão listadas em [NOTICE](../NOTICE).
