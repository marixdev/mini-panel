<p align="center"><img src="../logo.svg" alt="Mini Panel" width="72"></p>

<h1 align="center">Mini Panel</h1>

<p align="center">
Ein schlankes Hosting-Kontrollpanel für kleine VPS, geschrieben in Go. Ein einziges Binary, läuft problemlos auf 1 vCPU / 256 MiB RAM.<br>
<a href="https://mpanel.biz">mpanel.biz</a> · <a href="https://mpanel.biz/install/">Installation</a> · <a href="https://github.com/marixdev/mini-panel/releases">Releases</a> · <a href="https://demo.mpanel.biz">Demo</a> · <a href="https://t.me/minipanelbiz">Telegram</a>
</p>

<p align="center"><a href="../README.md">English</a> · <a href="README.vi.md">Tiếng Việt</a> · <a href="README.zh.md">简体中文</a> · <a href="README.ja.md">日本語</a> · <a href="README.ko.md">한국어</a> · <b>Deutsch</b> · <a href="README.fr.md">Français</a> · <a href="README.es.md">Español</a> · <a href="README.pt.md">Português (Brasil)</a> · <a href="README.id.md">Bahasa Indonesia</a> · <a href="README.ru.md">Русский</a> · <a href="README.tr.md">Türkçe</a> · <a href="README.th.md">ไทย</a> · <a href="README.fil.md">Filipino</a></p>

---

## Installation

Melden Sie sich als root auf dem VPS an und führen Sie aus:

```sh
curl -fsSL https://mpanel.biz/install.sh | sh
```

Der Installer prüft die minisign-Signatur von SHA256SUMS und die Programmprüfsumme. PHP, Node.js und Datenbanken sind optional.

Nginx 1.30.9 auf allen Familien. PageSpeed auf Debian/Ubuntu, EL und Alpine amd64/arm64 im vollständigen Speicherprofil (nominell ab 512 MiB); ModSecurity optional. SELinux enforcing beibehalten.

Wenn er fertig ist, öffnen Sie den ausgegebenen Einrichtungslink (`https://<IP>:2610/setup?t=…`), um das Administratorkonto anzulegen. Der Link enthält einen Einmalschlüssel und funktioniert, bis das Konto existiert. Mit `mpn web setup-link` wird er erneut angezeigt.

Optionen: `MPN_VERSION=1.0.2` installiert eine feste Version, `MPN_PANEL_PORT=2610` ändert den Panel-Port.

**Betriebssysteme:** Ubuntu 22.04, 24.04, 26.04, Debian 12, 13 sowie AlmaLinux, Rocky Linux, CentOS Stream 9, 10, auf x86_64 oder arm64 (aarch64). Auf der RHEL-Familie bleibt SELinux aktiv und firewalld wird deaktiviert (das Panel verwaltet die Firewall mit nftables).


## Unterstützung und Grenzen in 1.5.0

- Mindestens 256 MiB RAM; 512 MiB empfohlen. Bei 256 MiB: statische Websites, Reverse-Proxy, PHP und SQLite-CLI; Datenbankverwaltung, schwere Dienste und Hintergrund-Apps sind ausgeblendet. 128 MiB werden nicht offiziell unterstützt.
- Alpine Linux 3.25 (amd64/arm64) nutzt OpenRC und musl-Pakete. HTTPS-Panel fest auf 2610; Websites standardmäßig öffentlich (80/443), SSH/SFTP separat. MySQL fehlt auf Alpine; MariaDB, PostgreSQL und Valkey (Redis-Protokoll) stehen im vollständigen Profil bereit.
- RAM-Erkennung unter systemd korrigiert: Prozesslimits blenden Funktionen nicht mehr fälschlich aus.
- Nginx 1.30.9 auf allen Familien. PageSpeed auf Debian/Ubuntu, EL und Alpine amd64/arm64 im vollständigen Speicherprofil (nominell ab 512 MiB); ModSecurity optional. SELinux enforcing beibehalten.
- PHP 5.6, 7.0–7.4, 8.0–8.5 und Node.js 18/20/22/24/26; alte Versionen nur zur Kompatibilität. Website-Übersicht → PHP-Erweiterungen: je Website schalten; ionCube bei Kompatibilität vorbereitet und zunächst deaktiviert. Integrierte oder nicht verfügbare Module sind nicht umschaltbar.
- SQLite optional, ohne Daemon. Unter Dienste installieren; im vollständigen Profil unter Website → Datenbanken private Dateien außerhalb des Webroots erstellen, löschen und verwalten. Zeilen/Tabellen bearbeiten und JSON, CSV sowie SQL-Literal-INSERT importieren/exportieren (100 Zeilen / 64 KiB pro Import, seitenweise Export). Kein beliebiges SQL oder vollständiger Dump; signierte Backups für vollständige Wiederherstellung.
- Kontoeinstellungen: TOTP nur für Anmeldung oder ausgewählte sensible Aktionen, später änderbar. Delegierte Rechte gelten nicht für neu erstellte Websites. Rohe nginx-Konfiguration nur für globale Administratoren. DB-Browser-Tickets sind begrenzt und laufen ab.
- Backups enthalten konsistente WAL-fähige SQLite-Snapshots; Wiederherstellung überschreibt keine bestehende ID. Auf Alpine läuft der DNS-Agent separat mit OpenRC; autoritatives DNS benötigt TCP und UDP 53.

- Alpine 3.25: bei Bedarf `apk add curl` ausführen. Websites sind standardmäßig über IPv4 und IPv6 (80/443) öffentlich; diese Ports in der Provider-Firewall freigeben. Panel-Port 2610 ist fest. Vor Updates sichern; ein Binär-Rollback stellt nicht alle Daten wieder her. Alpine unterstützt die Deinstallation über die Update-Seite oder `mpn uninstall` mit optionaler Website-Sicherung. E-Mail und DNS vorher separat exportieren.
- Systemd-Hintergrunddienste, rohe vHosts und systemd-Protokollanweisungen gelten für Debian/Ubuntu und EL, nicht Alpine. Unter Alpine verfügbare Website-Protokolle nutzen. Rohe vHosts dürfen nur globale Administratoren bearbeiten.
- Das volle Alpine-Speicherprofil (nominell ab 512 MiB) unterstützt den WordPress-Manager und Ein-Klick-PHP-Apps mit Nginx oder Apache-Hybrid sowie nativem oder selbst kompiliertem PHP gemäß Mindestversion (WordPress ≥7.4; Laravel/Yii ≥8.2; CodeIgniter/CakePHP ≥8.2; phpBB ≥7.2). PHP 8.1/8.2 nutzen bei Bedarf ein geprüftes intl-Modul. Für Composer-Apps wird 1 GiB RAM empfohlen. Altes PHP dient nur der Kompatibilität; Sicherheitsprüfungen der Abhängigkeiten bleiben aktiv. SSH/SFTP wird pro Website aktiviert.

[ionCube](https://github.com/marixdev/mini-panel/blob/main/docs/ioncube-compatibility.md)


## Funktionen

- **Websites:** PHP 5.6 sowie 7.0 bis 8.5 (ein PHP-FPM-Pool pro Site), Node.js 18 bis 24, Python, statische Sites und Reverse Proxies. Jede Site hat ihr eigenes Systemkonto, eigene Domain, SSH/SFTP, Dateiverwaltung, Web-Terminal, Cron, Logs und eine bearbeitbare vHost-Konfiguration (wird vor dem Laden mit `nginx -t` geprüft).
- **App-Installer:** WordPress, Laravel, CodeIgniter 4, CakePHP, Yii 2 sowie ein WordPress-Manager (Updates, Plugins, Themes).
- **SSL:** Let's Encrypt mit vorheriger DNS-Prüfung und automatischer Erneuerung, eigene Zertifikate, CSR-Erzeugung. Das Panel besitzt außerdem ein eigenes Zertifikat.
- **Datenbanken:** MariaDB oder MySQL, ein Benutzer pro Datenbank, phpMyAdmin, das sich mit einem temporären Konto anmeldet.
- **E-Mail** (standardmäßig aus): Postfix, Dovecot, OpenDKIM. Domains, Postfächer und Aliase verwalten Sie innerhalb jeder Website. Fertige MX-, SPF-, DKIM- und DMARC-Einträge lassen sich direkt bei Cloudflare hinzufügen. Das Webmail [mpn-mail](https://github.com/marixdev/mpn-mail) beendet sich, wenn niemand es nutzt.

  Öffnen Sie **Website → E-Mail**. Das Formular für neue Postfächer enthält ein erzeugtes Passwort, das Sie ersetzen können. Um bis zu 50 Postfächer auf einmal anzulegen, laden Sie eine UTF-8-CSV-Datei, eine Excel-Arbeitsmappe (`.xlsx`) oder eine UTF-8-TXT-Datei hoch (maximal 256 KiB). CSV und das erste Arbeitsblatt in Excel verwenden die Spaltenreihenfolge `address,password,quota_mb`. TXT enthält eine Adresse pro Zeile. Verwenden Sie vollständige Adressen für die Mail-Domain der Website oder lokale Namen wie `support`. Lassen Sie das Passwort leer, um ein Passwort erzeugen zu lassen. Kopieren Sie erzeugte Passwörter aus dem Ergebnis, bevor Sie die Seite verlassen.
- **Backups:** nächtlich, 7 Stück werden aufbewahrt, Wiederherstellung über die Oberfläche, Kopie außerhalb des Servers per rclone zu Google Drive, S3 (Cloudflare R2, AWS, Wasabi), Backblaze B2, SFTP, WebDAV oder FTP. Jedes MANIFEST wird mit dem eigenen Schlüssel des Servers signiert.
- **Sicherheit:** eine nftables-Firewall, die weder SSH noch den Panel-Port aussperren kann, ModSecurity mit OWASP CRS, fail2ban, Zwei-Faktor-Anmeldung (TOTP) und die echten Adressen von Besuchern hinter Cloudflare.
- **Überwachung:** CPU, Arbeitsspeicher, Last, Netzwerk, Festplatte und Dienststatus über 24 Stunden.
- **Updates:** über **Update** im Hauptmenü oder `mpn update -apply`. Ein Release wird nur installiert, wenn seine Signatur zum im Programm eingebauten Schlüssel passt.
- **Oberfläche** in 14 Sprachen (Englisch, Vietnamesisch, vereinfachtes Chinesisch, Japanisch, Koreanisch, Deutsch, Französisch, Spanisch, brasilianisches Portugiesisch, Indonesisch, Russisch, Türkisch, Thai, Filipino), hell und dunkel.

## Funktionsweise

- `mpn web` stellt die Oberfläche als Benutzer ohne root-Rechte bereit. Es lauscht auf dem Unix-Socket `/run/mpn-web/web.sock`, den systemd bereithält und den nur nginx und phpMyAdmin öffnen dürfen. Davor sitzt nginx mit TLS.
- Node.js- und Python-Apps lauschen auf einem eigenen Unix-Socket (`/run/mpn-app/<site>/app.sock`, Pfad in `SOCKET` und `PORT`), den nur nginx erreichen kann. Auf der RHEL-Familie lauschen sie auf einem Port von `127.0.0.1`.
- `mpn root` ist ein Hilfsprozess, der als root läuft. Er lauscht auf einem Unix-Socket und akzeptiert nur eine feste Liste von Operationen. Jeder Wert wird erneut geprüft, bevor er zu einem Kommandozeilenargument wird. Eine Shell wird nicht verwendet.
- Passwörter, private Schlüssel und Zertifikate werden über die Standardeingabe übergeben, niemals in Argumenten, Logs oder der Datenbank.
- Jede Änderung am System ist ein Plan aus Schritten. Standardmäßig wird er nur angezeigt und erst mit `-apply` ausgeführt. Schlägt `nginx -t` oder ein Schritt fehl, werden die alten Dateien wiederhergestellt.
- nginx ist auf jedem Betriebssystem auf 1.30.9 festgelegt (von nginx.org, gesperrt mit `apt-mark hold` oder `dnf versionlock`). Ein `apt upgrade` oder `dnf upgrade` bricht daher nicht die für diese Version gebauten Module ([mpn-packages](https://github.com/marixdev/mpn-packages)). Jeder Download wird mit einer im Quelltext hinterlegten SHA-256 verglichen. Node.js-Releases müssen zusätzlich eine gültige Signatur eines Node.js-Releasers tragen.
- Die Daten des Panels liegen in SQLite unter `/var/lib/mpn/mpn.db`, Modus 0600.

## Zugehörige Repositories

Das Panel lädt diese Komponenten aus ihren Releases herunter und prüft die im Quelltext festgelegte SHA-256.

| Repository | Verwendet vom Panel für | Festgelegt in |
|---|---|---|
| [marixdev/mpn-mail](https://github.com/marixdev/mpn-mail) | Webmail unter `/webmail/` (ein angepasstes lilmail) | `internal/mail/webmail.go` |
| [marixdev/mpn-packages](https://github.com/marixdev/mpn-packages) | PageSpeed- und ModSecurity-Module für nginx 1.30.9; PHP 5.6 sowie 7.0 bis 7.3 und das OWASP CRS für AlmaLinux, Rocky Linux, CentOS Stream | `internal/installer/nginx.go`, `internal/installer/el.go` |

## Kommandozeile

```
mpn version | update | tune | plan | site | db | backup | cron | firewall | security | panel | cloud | app | wp | mail | services | root | web
```

Fügen Sie `-h` nach einem Unterbefehl hinzu, um dessen Optionen anzuzeigen. Befehle, die das System verändern, zeigen nur an, was sie tun würden, sofern Sie nicht `-apply` angeben. Passwort vergessen: `mpn web passwd`. Authenticator-App verloren: `mpn web 2fa-off`.

| Was | Wo |
|---|---|
| Binary | `/usr/local/bin/mpn` sowie `/usr/local/bin/mpn-cloud` (dasselbe Programm mit rclone, für Kopien außerhalb des Servers) |
| Datenbank des Panels | `/var/lib/mpn/mpn.db` |
| Zertifikate jeder Site | `/etc/mpn/certs/<site>/` |
| nginx-Logs jeder Site | `/var/log/mpn/sites/<site>/` |
| Backups | `/var/backups/mpn/<site>/<time>/` |
| Signaturschlüssel für Backups | `/etc/mpn/backup.key` |
| Dienste | `mpn-root`, `mpn-web.socket`, `mpn-web`, `mpn-renew.timer`, `mpn-backup.timer` |

## Aus dem Quellcode bauen

Erfordert Go 1.27 oder neuer:

```sh
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -o mpn ./cmd/mpn
```

Die Tests starten Sie mit `go test ./...`. Die CI führt bei jedem Push gofmt, vet, die Tests und govulncheck aus ([ci.yml](../.github/workflows/ci.yml)). Releases werden von GitHub Actions gebaut und signiert, sobald ein `v*`-Tag gepusht wird ([release.yml](../.github/workflows/release.yml)). Die Release-Notes stammen aus dem Abschnitt der jeweiligen Version in der [CHANGELOG.md](../CHANGELOG.md). Nach Änderungen an Vorlagen in `internal/web` bauen Sie das CSS mit Tailwind v4 neu: `tailwindcss -i assets/input.css -o assets/app.css --minify`. Der CodeMirror-Editor wird in `tools/editor` gebaut.

## Lizenz

Mini Panel wird unter der [GNU General Public License v3.0](../LICENSE) veröffentlicht. Drittanbieter-Bibliotheken und deren Lizenzen sind in [NOTICE](../NOTICE) aufgeführt.
