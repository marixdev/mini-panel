<p align="center"><img src="../logo.svg" alt="Mini Panel" width="72"></p>

<h1 align="center">Mini Panel</h1>

<p align="center">
Magaan na hosting control panel para sa maliliit na VPS, nakasulat sa Go. Iisang binary lang, maayos tumakbo sa 1 vCPU / 256 MiB RAM.<br>
<a href="https://mpanel.biz">mpanel.biz</a> · <a href="https://mpanel.biz/install/">I-install</a> · <a href="https://github.com/marixdev/mini-panel/releases">Mga Release</a> · <a href="https://demo.mpanel.biz">Demo</a> · <a href="https://t.me/minipanelbiz">Telegram</a>
</p>

<p align="center"><a href="../README.md">English</a> · <a href="README.vi.md">Tiếng Việt</a> · <a href="README.zh.md">简体中文</a> · <a href="README.ja.md">日本語</a> · <a href="README.ko.md">한국어</a> · <a href="README.de.md">Deutsch</a> · <a href="README.fr.md">Français</a> · <a href="README.es.md">Español</a> · <a href="README.pt.md">Português (Brasil)</a> · <a href="README.id.md">Bahasa Indonesia</a> · <a href="README.ru.md">Русский</a> · <a href="README.tr.md">Türkçe</a> · <a href="README.th.md">ไทย</a> · <b>Filipino</b></p>

---

## I-install

Mag-log in sa VPS bilang root at patakbuhin ang:

```sh
curl -fsSL https://mpanel.biz/install.sh | sh
```

Bine-verify ng installer ang minisign signature ng SHA256SUMS at checksum ng binary. Opsyonal ang PHP, Node.js at database.

Nginx 1.30.9 sa lahat ng pamilya. PageSpeed sa Debian/Ubuntu, EL at Alpine amd64/arm64 na may full memory profile (nominal na 512 MiB pataas); opsyonal ang ModSecurity. Panatilihing enforcing ang SELinux.

Pagkatapos matapos, buksan ang setup link na ipi-print nito (`https://<IP>:2610/setup?t=…`) para gumawa ng administrator account. Dala ng link ang isang beses-gamiting key at gumagana ito hanggang may account na. Ipi-print ulit ito ng `mpn web setup-link`.

Mga opsyon: `MPN_VERSION=1.0.2` para mag-install ng nakapirming bersyon, `MPN_PANEL_PORT=2610` para palitan ang port ng panel.

**Mga operating system:** Ubuntu 22.04, 24.04, 26.04, Debian 12, 13, at AlmaLinux, Rocky Linux, CentOS Stream 9, 10, sa x86_64 o arm64 (aarch64). Sa RHEL family, nananatiling naka-on ang SELinux at naka-off ang firewalld (nftables ang ginagamit ng panel para sa firewall).


## Suporta at limitasyon ng 1.5.0

- Minimum 256 MiB RAM; 512 MiB ang inirerekomenda. Sa 256 MiB: static, reverse proxy, PHP at SQLite CLI; nakatago ang pamamahala ng database, mabibigat na serbisyo at background app. Hindi opisyal na suportado ang 128 MiB.
- Gumagamit ang Alpine Linux 3.25 (amd64/arm64) ng OpenRC at native musl packages. Nakapirmi ang HTTPS panel sa 2610; public ang website (80/443) bilang default at hiwalay ang SSH/SFTP. Walang MySQL sa Alpine; available ang MariaDB, PostgreSQL at Valkey (Redis protocol) sa full profile.
- Inayos ang RAM detection sa systemd: hindi na maling itinatago ng limitasyon ng bawat proseso ang mga feature.
- Nginx 1.30.9 sa lahat ng pamilya. PageSpeed sa Debian/Ubuntu, EL at Alpine amd64/arm64 na may full memory profile (nominal na 512 MiB pataas); opsyonal ang ModSecurity. Panatilihing enforcing ang SELinux.
- PHP 5.6, 7.0–7.4, 8.0–8.5 at Node.js 18/20/22/24/26; mga lumang bersyon para lamang sa compatibility. Website Overview → PHP Extensions: switch kada site; inihahanda ang ionCube kapag compatible at off hanggang i-enable. Hindi maaaring i-toggle ang built-in o unavailable modules.
- Opsyonal ang SQLite, walang daemon. I-install sa Services; sa full profile, Website → Databases ay lumilikha, nagtatanggal at namamahala ng private files sa labas ng web root. Edit rows/tables, import/export JSON, CSV at literal SQL INSERT (100 row / 64 KiB bawat import, paginated export). Walang arbitrary SQL o full dump; signed backup para sa buong recovery.
- Account settings: TOTP sa login lamang o piling sensitibong aksyon, mababago sa kalaunan. Hindi muling nalalapat ang delegated role sa recreated site. Raw nginx config para lamang sa global admin. Limitado at nag-e-expire ang DB browser ticket.
- May consistent WAL-aware SQLite snapshot ang backup; hindi ino-overwrite ang umiiral na ID sa restore. Sa Alpine, hiwalay na OpenRC service ang DNS Agent; kailangan ng TCP at UDP 53 ang authoritative DNS.

- Alpine 3.25: patakbuhin ang `apk add curl` kung wala ang curl. Public ang mga website sa IPv4 at IPv6 (80/443) bilang default; payagan ang mga port sa firewall ng provider. Fixed ang panel port 2610. Mag-backup bago mag-update; hindi buong data rollback ang binary rollback. Sinusuportahan ng Alpine ang pag-uninstall ng Mini Panel mula sa Update page o `mpn uninstall`, na may opsyong mag-backup muna ng mga website. I-export nang hiwalay ang email at DNS bago mag-uninstall.
- Ang systemd background services, raw vHost at mga gabay sa systemd logs ay para sa Debian/Ubuntu at EL, hindi Alpine. Gamitin ang available website logs sa Alpine. Global administrator lang ang maaaring mag-edit ng raw vHost.
- Sa full memory profile ng Alpine (nominal na 512 MiB o higit pa), suportado ang WordPress manager at one-click PHP apps sa Nginx o Apache hybrid gamit ang native o source-built PHP ayon sa minimum (WordPress ≥7.4; Laravel/Yii ≥8.2; CodeIgniter/CakePHP ≥8.2; phpBB ≥7.2). Gumagamit ang PHP 8.1/8.2 ng verified intl module kung kailangan. Inirerekomenda ang 1 GiB para sa Composer. Pang-compatibility lamang ang lumang PHP; hindi nilalaktawan ang dependency security checks. Hiwalay ang SSH/SFTP kada website.

[ionCube](https://github.com/marixdev/mini-panel/blob/main/docs/ioncube-compatibility.md)


## Mga Feature

- **Mga website:** PHP 5.6 at 7.0 hanggang 8.5 (isang PHP-FPM pool bawat site), Node.js 18 hanggang 24, Python, static na site at reverse proxy. Bawat site ay may sariling system account, domain, SSH/SFTP, file manager, web terminal, cron, log, at vHost na maaaring i-edit (sinusuri gamit ang `nginx -t` bago i-load).
- **App installer:** WordPress, Laravel, CodeIgniter 4, CakePHP, Yii 2, kasama ang WordPress manager (mga update, plugin, theme).
- **SSL:** Let's Encrypt na may DNS check muna at awtomatikong renewal, custom na certificate, at CSR generation. May sariling certificate din ang panel.
- **Mga database:** MariaDB o MySQL, isang user bawat database, phpMyAdmin na pumapasok gamit ang pansamantalang account.
- **Email** (naka-off bilang default): Postfix, Dovecot, OpenDKIM. Ang mga domain, mailbox, at alias ay minamanage sa loob ng bawat website, kasama ang handang MX/SPF/DKIM/DMARC record na madaling idagdag direkta sa Cloudflare. Kusang nagsasara ang [mpn-mail](https://github.com/marixdev/mpn-mail) web mail kapag walang gumagamit.

  Buksan ang **Website → Email**. Nagsisimula ang bagong mailbox form sa nabuong password na maaari mong palitan. Para gumawa ng hanggang 50 mailbox nang sabay, mag-upload ng UTF-8 CSV, Excel `.xlsx` workbook, o UTF-8 TXT na file (pinakamalaki 256 KiB). Ang CSV at ang unang worksheet sa Excel ay gumagamit ng `address,password,quota_mb` sa ganoong pagkakasunod. Ang TXT ay may isang address bawat linya. Gumamit ng buong address para sa mail domain ng website, o mga local name tulad ng `support`. Iwanang blangko ang password para may mabuo. Kopyahin ang mga nabuong password mula sa resulta bago umalis sa page.
- **Backup:** gabi-gabi, 7 ang itinatago, mare-restore mula sa interface, kinokopya palabas ng server sa pamamagitan ng rclone papunta sa Google Drive, S3 (Cloudflare R2, AWS, Wasabi), Backblaze B2, SFTP, WebDAV o FTP. Bawat MANIFEST ay pinipirmahan ng sariling key ng makina.
- **Seguridad:** nftables firewall na hindi kayang i-lock out ang SSH o ang panel port, ModSecurity na may OWASP CRS, fail2ban, two-factor sign-in (TOTP), tunay na address ng mga bisita kapag nasa likod ng Cloudflare ang site.
- **Monitoring:** CPU, memory, load, network, disk at status ng service sa loob ng 24 na oras.
- **Mga update:** mula sa **Update** sa main menu o `mpn update -apply`; ini-install lang ang isang release kapag tumugma ang signature nito sa key na naka-built sa program.
- **Interface** sa 14 na wika (Ingles, Vietnamese, Simplified Chinese, Japanese, Korean, German, French, Spanish, Brazilian Portuguese, Indonesian, Russian, Turkish, Thai, Filipino), light at dark.

## Paano ito gumagana

- Nagsisilbi ang `mpn web` sa interface bilang user na walang root rights. Nakikinig ito sa Unix socket na `/run/mpn-web/web.sock`, na pinananatili ng systemd at tanging nginx at phpMyAdmin lang ang pwedeng magbukas, at nasa likod ito ng nginx na may TLS.
- Nakikinig ang Node.js at Python app sa sarili nilang Unix socket (`/run/mpn-app/<site>/app.sock`, nasa `SOCKET` at `PORT` ang path) na tanging nginx lang ang makaka-abot. Sa RHEL family, nakikinig sila sa port ng `127.0.0.1`.
- Ang `mpn root` ay helper na tumatakbo bilang root. Nakikinig ito sa Unix socket at tumatanggap lang ng nakapirming listahan ng operasyon. Bawat value ay sinusuri ulit bago maging command-line argument, at walang shell na kasali.
- Dumadaan ang mga password, private key, at certificate sa standard input, hindi sa arguments, log, o database.
- Bawat pagbabago sa makina ay isang plano ng mga hakbang. Ipinapakita lang ito bilang default, at tumatakbo lang kapag may `-apply`. Kapag nabigo ang `nginx -t` o isang hakbang, ibinabalik ang mga lumang file.
- Nakapirmi sa 1.30.9 ang nginx sa bawat operating system (galing sa nginx.org, naka-hold gamit ang `apt-mark hold` o `dnf versionlock`), kaya hindi nasisira ng `apt upgrade` o `dnf upgrade` ang mga module na naka-build para sa bersyong iyon ([mpn-packages](https://github.com/marixdev/mpn-packages)). Bawat download ay inihahambing sa SHA-256 na nakasulat sa source, at ang mga Node.js release ay dapat ding may valid na signature ng isang Node.js releaser.
- Nasa SQLite ang data ng panel, `/var/lib/mpn/mpn.db`, mode 0600.

## Mga kasamang repository

Dina-download ng panel ang mga component na ito mula sa kanilang mga release at chine-check ang SHA-256 na nakapirmi sa source:

| Repository | Ginagamit ng panel para sa | Nakapirmi sa |
|---|---|---|
| [marixdev/mpn-mail](https://github.com/marixdev/mpn-mail) | Web mail sa `/webmail/` (na-customize na lilmail) | `internal/mail/webmail.go` |
| [marixdev/mpn-packages](https://github.com/marixdev/mpn-packages) | PageSpeed at ModSecurity module na naka-build para sa nginx 1.30.9; PHP 5.6 at 7.0 hanggang 7.3 at ang OWASP CRS para sa AlmaLinux, Rocky Linux, CentOS Stream | `internal/installer/nginx.go`, `internal/installer/el.go` |

## Command line

```
mpn version | update | tune | plan | site | db | backup | cron | firewall | security | panel | cloud | app | wp | mail | services | root | web
```

Idagdag ang `-h` pagkatapos ng subcommand para makita ang mga flag nito. Ang mga command na nagbabago sa makina ay nagpapakita lang kung ano ang gagawin nila maliban kung may kasamang `-apply`. Nakalimutan ang password: `mpn web passwd`. Nawala ang authenticator app: `mpn web 2fa-off`.

| Ano | Saan |
|---|---|
| Binary | `/usr/local/bin/mpn`, at `/usr/local/bin/mpn-cloud` (parehong program na may rclone, para sa mga off-site copy) |
| Database ng panel | `/var/lib/mpn/mpn.db` |
| Mga certificate ng bawat site | `/etc/mpn/certs/<site>/` |
| Mga nginx log ng bawat site | `/var/log/mpn/sites/<site>/` |
| Mga backup | `/var/backups/mpn/<site>/<time>/` |
| Backup signing key | `/etc/mpn/backup.key` |
| Mga service | `mpn-root`, `mpn-web.socket`, `mpn-web`, `mpn-renew.timer`, `mpn-backup.timer` |

## Pag-build mula sa source

Kailangan ang Go 1.27 o mas bago:

```sh
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -o mpn ./cmd/mpn
```

Patakbuhin ang mga test gamit ang `go test ./...`; pinapatakbo ng CI ang gofmt, vet, mga test at govulncheck sa bawat push ([ci.yml](../.github/workflows/ci.yml)). Ginagawa at pinipirmahan ng GitHub Actions ang mga release kapag may na-push na `v*` tag ([release.yml](../.github/workflows/release.yml)); galing sa seksyon ng bersyong iyon sa [CHANGELOG.md](../CHANGELOG.md) ang release notes. Pagkatapos i-edit ang mga template sa `internal/web`, i-rebuild ang CSS gamit ang Tailwind v4: `tailwindcss -i assets/input.css -o assets/app.css --minify`. Naka-build sa `tools/editor` ang CodeMirror editor.

## Lisensya

Ang Mini Panel ay inilalabas sa ilalim ng [GNU General Public License v3.0](../LICENSE). Nakalista sa [NOTICE](../NOTICE) ang mga third-party library at ang kanilang mga lisensya.
