<p align="center"><img src="../logo.svg" alt="Mini Panel" width="72"></p>

<h1 align="center">Mini Panel</h1>

<p align="center">
Легковесная панель управления хостингом для небольших VPS, написанная на Go. Один бинарный файл, хорошо работает на 1 vCPU / 1 GB RAM.<br>
<a href="https://mpanel.biz">mpanel.biz</a> · <a href="https://mpanel.biz/install/">Установка</a> · <a href="https://github.com/marixdev/mini-panel/releases">Релизы</a> · <a href="https://demo.mpanel.biz">Демо</a> · <a href="https://t.me/minipanelbiz">Telegram</a>
</p>

<p align="center"><a href="../README.md">English</a> · <a href="README.vi.md">Tiếng Việt</a> · <a href="README.zh.md">简体中文</a> · <a href="README.ja.md">日本語</a> · <a href="README.ko.md">한국어</a> · <a href="README.de.md">Deutsch</a> · <a href="README.fr.md">Français</a> · <a href="README.es.md">Español</a> · <a href="README.pt.md">Português (Brasil)</a> · <a href="README.id.md">Bahasa Indonesia</a> · <b>Русский</b> · <a href="README.tr.md">Türkçe</a> · <a href="README.th.md">ไทย</a> · <a href="README.fil.md">Filipino</a></p>

---

## Установка

Войдите на VPS под root и выполните:

```sh
curl -fsSL https://mpanel.biz/install.sh | sh
```

Установщик проверяет операционную систему, скачивает `mpn` из последнего релиза на GitHub и сверяет его SHA-256 с `SHA256SUMS`. Затем он устанавливает nginx 1.30.7 с модулем PageSpeed и панель на порту 2610 с самоподписанным сертификатом. Модуль ModSecurity устанавливается только если вы включите web application firewall на вкладке Security. Установщик **не** устанавливает PHP, Node.js или базу данных: их вы выбираете позже на странице Services панели.

По окончании откройте выведенную ссылку настройки (`https://<IP>:2610/setup?t=…`), чтобы создать учетную запись администратора. Ссылка содержит одноразовый ключ и работает, пока учетная запись не создана. Команда `mpn web setup-link` выводит ее повторно.

Параметры: `MPN_VERSION=1.0.2` устанавливает фиксированную версию, `MPN_PANEL_PORT=2610` меняет порт панели.

**Операционные системы:** Ubuntu 22.04, 24.04, 26.04, Debian 12, 13, а также AlmaLinux, Rocky Linux, CentOS Stream 9, 10, на x86_64 или arm64 (aarch64). В семействе RHEL SELinux остается включенным, а firewalld отключается (панель управляет файрволом через nftables).

## Возможности

- **Сайты:** PHP 5.6 и от 7.0 до 8.5 (один пул PHP-FPM на сайт), Node.js от 18 до 24, Python, статические сайты и обратные прокси. У каждого сайта есть собственная системная учетная запись, домен, SSH/SFTP, файловый менеджер, веб-терминал, cron, журналы и редактируемый vHost (проверяется через `nginx -t` перед загрузкой).
- **Установщик приложений:** WordPress, Laravel, CodeIgniter 4, CakePHP, Yii 2, а также менеджер WordPress (обновления, плагины, темы).
- **SSL:** Let's Encrypt с предварительной проверкой DNS и автоматическим продлением, пользовательские сертификаты, генерация CSR. У панели есть собственный сертификат.
- **Базы данных:** MariaDB или MySQL, один пользователь на базу, phpMyAdmin, который входит под временной учетной записью.
- **Почта** (по умолчанию выключена): Postfix, Dovecot, OpenDKIM. Домены, почтовые ящики и псевдонимы управляются внутри каждого сайта, с готовыми записями MX/SPF/DKIM/DMARC, которые можно сразу добавить в Cloudflare. Веб-почта [mpn-mail](https://github.com/marixdev/mpn-mail) завершает работу, когда ей никто не пользуется.

  Откройте **Website → Email**. Форма нового почтового ящика начинается со сгенерированного пароля, который можно заменить. Чтобы создать сразу до 50 ящиков, загрузите CSV в кодировке UTF-8, книгу Excel `.xlsx` или текстовый файл TXT в кодировке UTF-8 (максимум 256 КиБ). CSV и первый лист Excel используют порядок `address,password,quota_mb`. TXT содержит один адрес в строке. Используйте полные адреса для почтового домена сайта или локальные имена, например `support`. Оставьте пароль пустым, чтобы сгенерировать его. Скопируйте созданные пароли из результата, прежде чем покинуть страницу.
- **Резервные копии:** ежедневно, хранится 7 копий, восстановление из интерфейса, копирование за пределы сервера через rclone в Google Drive, S3 (Cloudflare R2, AWS, Wasabi), Backblaze B2, SFTP, WebDAV или FTP. Каждый MANIFEST подписывается ключом самой машины.
- **Безопасность:** файрвол на nftables, который не может заблокировать SSH или порт панели, ModSecurity с OWASP CRS, fail2ban, двухфакторный вход (TOTP), настоящие адреса посетителей за Cloudflare.
- **Мониторинг:** CPU, память, нагрузка, сеть, диск и состояние служб за 24 часа.
- **Обновления:** из пункта **Update** главного меню или командой `mpn update -apply`; релиз устанавливается только если его подпись совпадает с ключом, встроенным в программу.
- **Интерфейс** на 14 языках (английский, вьетнамский, упрощенный китайский, японский, корейский, немецкий, французский, испанский, бразильский португальский, индонезийский, русский, турецкий, тайский, филиппинский), светлая и темная темы.

## Как это устроено

- `mpn web` отдает интерфейс от имени пользователя без прав root. Он слушает Unix-сокет `/run/mpn-web/web.sock`, который держит systemd и который могут открыть только nginx и phpMyAdmin. Перед ним стоит nginx с TLS.
- Приложения Node.js и Python слушают собственный Unix-сокет (`/run/mpn-app/<site>/app.sock`, путь указан в `SOCKET` и `PORT`), до которого может достучаться только nginx. В семействе RHEL они слушают порт на `127.0.0.1`.
- `mpn root` — это помощник, работающий от root. Он слушает Unix-сокет и принимает только фиксированный список операций. Каждое значение проверяется повторно, прежде чем стать аргументом командной строки, и shell не участвует.
- Пароли, закрытые ключи и сертификаты передаются через стандартный ввод, никогда не через аргументы, журналы или базу данных.
- Каждое изменение на машине — это план из шагов. По умолчанию план только показывается, выполняется он с `-apply`. Если `nginx -t` или какой-либо шаг завершится ошибкой, старые файлы восстанавливаются.
- nginx зафиксирован на версии 1.30.7 во всех операционных системах (берется с nginx.org, удерживается командой `apt-mark hold` или `dnf versionlock`), поэтому `apt upgrade` или `dnf upgrade` не ломают модули, собранные для этой версии ([mpn-packages](https://github.com/marixdev/mpn-packages)). Каждая загрузка сверяется с SHA-256, записанным в исходном коде, а релизы Node.js также должны иметь корректную подпись одного из релизных инженеров Node.js.
- Данные панели хранятся в SQLite, `/var/lib/mpn/mpn.db`, режим 0600.

## Сопутствующие репозитории

Панель скачивает эти компоненты из их релизов и проверяет SHA-256, зафиксированный в исходном коде:

| Репозиторий | Для чего используется панелью | Зафиксировано в |
|---|---|---|
| [marixdev/mpn-mail](https://github.com/marixdev/mpn-mail) | Веб-почта по адресу `/webmail/` (доработанный lilmail) | `internal/mail/webmail.go` |
| [marixdev/mpn-packages](https://github.com/marixdev/mpn-packages) | Модули PageSpeed и ModSecurity, собранные для nginx 1.30.7; PHP 5.6 и от 7.0 до 7.3, а также OWASP CRS для AlmaLinux, Rocky Linux, CentOS Stream | `internal/installer/nginx.go`, `internal/installer/el.go` |

## Командная строка

```
mpn version | update | tune | plan | site | db | backup | cron | firewall | security | panel | cloud | app | wp | mail | services | root | web
```

Добавьте `-h` после подкоманды, чтобы увидеть ее флаги. Команды, которые меняют машину, только показывают, что они сделают, если не указан `-apply`. Забыли пароль: `mpn web passwd`. Потеряли приложение-аутентификатор: `mpn web 2fa-off`.

| Что | Где |
|---|---|
| Бинарный файл | `/usr/local/bin/mpn` и `/usr/local/bin/mpn-cloud` (та же программа с rclone, для копий за пределами сервера) |
| База данных панели | `/var/lib/mpn/mpn.db` |
| Сертификаты каждого сайта | `/etc/mpn/certs/<site>/` |
| Журналы nginx каждого сайта | `/var/log/mpn/sites/<site>/` |
| Резервные копии | `/var/backups/mpn/<site>/<time>/` |
| Ключ подписи резервных копий | `/etc/mpn/backup.key` |
| Службы | `mpn-root`, `mpn-web.socket`, `mpn-web`, `mpn-renew.timer`, `mpn-backup.timer` |

## Сборка из исходного кода

Требуется Go 1.27 или новее:

```sh
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -o mpn ./cmd/mpn
```

Запустите тесты командой `go test ./...`. CI выполняет gofmt, vet, тесты и govulncheck при каждом push ([ci.yml](../.github/workflows/ci.yml)). Релизы собираются и подписываются GitHub Actions при отправке тега `v*` ([release.yml](../.github/workflows/release.yml)); текст релиза берется из раздела этой версии в [CHANGELOG.md](../CHANGELOG.md). После редактирования шаблонов в `internal/web` пересоберите CSS с Tailwind v4: `tailwindcss -i assets/input.css -o assets/app.css --minify`. Редактор CodeMirror собирается в `tools/editor`.

## Лицензия

Mini Panel распространяется по [GNU General Public License v3.0](../LICENSE). Сторонние библиотеки и их лицензии перечислены в [NOTICE](../NOTICE).
