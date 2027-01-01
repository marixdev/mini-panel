# Changelog

Alle wichtigen Änderungen an Mini Panel werden hier festgehalten. Versionsnummern folgen [Semantic Versioning](https://semver.org/).

Übersetzt aus [CHANGELOG.md](../CHANGELOG.md) (Englisch). Weitere Sprachen: [English](../CHANGELOG.md) · [Tiếng Việt](CHANGELOG.vi.md) · [简体中文](CHANGELOG.zh.md) · [日本語](CHANGELOG.ja.md) · [한국어](CHANGELOG.ko.md) · **Deutsch** · [Français](CHANGELOG.fr.md) · [Español](CHANGELOG.es.md) · [Português (Brasil)](CHANGELOG.pt.md) · [Bahasa Indonesia](CHANGELOG.id.md) · [Русский](CHANGELOG.ru.md) · [Türkçe](CHANGELOG.tr.md) · [ไทย](CHANGELOG.th.md) · [Filipino](CHANGELOG.fil.md)

## [Unreleased]

## [1.5.0] - 2027-01-01

- Mindestens 256 MiB RAM; 512 MiB empfohlen. Bei 256 MiB: statische Websites, Reverse-Proxy, PHP und SQLite-CLI; Datenbankverwaltung, schwere Dienste und Hintergrund-Apps sind ausgeblendet. 128 MiB werden nicht offiziell unterstützt.
- Alpine Linux 3.25 (amd64/arm64) nutzt OpenRC und musl-Pakete. HTTPS-Panel fest auf 2610; Websites standardmäßig öffentlich (80/443), SSH/SFTP separat. MySQL fehlt auf Alpine; MariaDB, PostgreSQL und Valkey (Redis-Protokoll) stehen im vollständigen Profil bereit.
- RAM-Erkennung unter systemd korrigiert: Prozesslimits blenden Funktionen nicht mehr fälschlich aus.
- Nginx 1.30.9 auf allen Familien. PageSpeed auf Debian/Ubuntu, EL und Alpine amd64/arm64 im vollständigen Speicherprofil (nominell ab 512 MiB); ModSecurity mit OWASP CRS ist auf allen drei OS-Familien verfügbar und wird auf Alpine im vollständigen Speicherprofil beim Aktivieren automatisch installiert. SELinux enforcing beibehalten.
- PHP 5.6, 7.0–7.4, 8.0–8.5 und Node.js 18/20/22/24/26; alte Versionen nur zur Kompatibilität. Website-Übersicht → PHP-Erweiterungen: je Website schalten; ionCube bei Kompatibilität vorbereitet und zunächst deaktiviert. Integrierte oder nicht verfügbare Module sind nicht umschaltbar.
- SQLite optional, ohne Daemon. Unter Dienste installieren; im vollständigen Profil unter Website → Datenbanken private Dateien außerhalb des Webroots erstellen, löschen und verwalten. Zeilen/Tabellen bearbeiten und JSON, CSV sowie SQL-Literal-INSERT importieren/exportieren (100 Zeilen / 64 KiB pro Import, seitenweise Export). Kein beliebiges SQL oder vollständiger Dump; signierte Backups für vollständige Wiederherstellung.
- Kontoeinstellungen: TOTP nur für Anmeldung oder ausgewählte sensible Aktionen, später änderbar. Delegierte Rechte gelten nicht für neu erstellte Websites. Rohe nginx-Konfiguration nur für globale Administratoren. DB-Browser-Tickets sind begrenzt und laufen ab.
- Backups enthalten konsistente WAL-fähige SQLite-Snapshots; Wiederherstellung überschreibt keine bestehende ID. Auf Alpine läuft der DNS-Agent separat mit OpenRC; autoritatives DNS benötigt TCP und UDP 53.

- Alpine 3.25: bei Bedarf `apk add curl` ausführen. Websites sind standardmäßig über IPv4 und IPv6 (80/443) öffentlich; diese Ports in der Provider-Firewall freigeben. Panel-Port 2610 ist fest. Vor Updates sichern; ein Binär-Rollback stellt nicht alle Daten wieder her. Alpine unterstützt die Deinstallation über die Update-Seite oder `mpn uninstall` mit optionaler Website-Sicherung. E-Mail und DNS vorher separat exportieren.
- Systemd-Hintergrunddienste, rohe vHosts und systemd-Protokollanweisungen gelten für Debian/Ubuntu und EL, nicht Alpine. Unter Alpine verfügbare Website-Protokolle nutzen. Rohe vHosts dürfen nur globale Administratoren bearbeiten.
- Das volle Alpine-Speicherprofil (nominell ab 512 MiB) unterstützt den WordPress-Manager und Ein-Klick-PHP-Apps mit Nginx oder Apache-Hybrid sowie nativem oder selbst kompiliertem PHP gemäß Mindestversion (WordPress ≥7.4; Laravel/Yii ≥8.2; CodeIgniter/CakePHP ≥8.2; phpBB ≥7.2). PHP 8.1/8.2 nutzen bei Bedarf ein geprüftes intl-Modul. Für Composer-Apps wird 1 GiB RAM empfohlen. Altes PHP dient nur der Kompatibilität; Sicherheitsprüfungen der Abhängigkeiten bleiben aktiv. SSH/SFTP wird pro Website aktiviert.

[ionCube](https://github.com/marixdev/mini-panel/blob/main/docs/ioncube-compatibility.md)

## [1.4.1] - 2026-12-27

- Automatische BIND9-Installation und primäres lokales DNS für AlmaLinux, Rocky Linux, CentOS Stream und RHEL. Der Dienst nutzt native RPM-Pakete und SELinux-Kontexte; bestehende Debian- und Ubuntu-Konfigurationen bleiben unverändert.
- Dateiberechtigungen der BIND-Zonen bei restriktiver umask korrigiert, auch nach der Registrierung eines DNS-Agenten.

## [1.4.0] - 2026-12-23

### Hinzugefügt

- Optionales autoritatives DNS mit BIND9 und primären sowie sekundären Zonen. Im DNS-Menü bleiben Cloudflare und Lokales DNS in getrennten Registerkarten. Ein eigenständiger DNS-Agent unterstützt sekundäre Server mit Debian und der RHEL-Familie ohne Webpanel.
- Sekundäre DNS-Agenten über SSH direkt im Panel installieren und registrieren, mit Bestätigung des Host-Fingerabdrucks und laufender Fortschrittsanzeige. Die Synchronisierung wird durch Vergleich der autoritativen SOA-Seriennummern geprüft.
- Verbesserte Zonenlisten und Verwaltung der DNS-Einträge auf Mobilgeräten.

## [1.3.9] - 2026-12-20

### Hinzugefügt

- Administratoren können den Typ einer bestehenden Website in der Übersicht zwischen allen unterstützten Typen ändern. Mini Panel erhält das Website-Konto und die Daten und stellt bei einem Fehler die vorherige Konfiguration wieder her.

## [1.3.8] - 2026-12-14

### Hinzugefügt

- Neuer Website-Typ Go / Linux-Binärdatei mit systemd-Dienst und nginx-Reverse-Proxy.

### Sicherheit

- Go und Laufzeitabhängigkeiten auf Versionen mit Sicherheitskorrekturen aktualisiert.

## [1.3.7] - 2026-12-12

- Die Einrichtung von Cloudflare DNS und der Website-Geschwindigkeitstest sind in allen Panel-Sprachen verfügbar.

## [1.3.6] - 2026-12-11

### Hinzugefügt

- Das Website-Terminal erhält gespeicherte Befehle und einen nur für Administratoren sichtbaren Befehlsverlauf. Der Verlauf wird bis zu 72 Stunden aufbewahrt.
- Gemeinsame Cloudflare-DNS-Verwaltung, Abfragen der Domainregistrierung sowie Warnungen vor ablaufenden Domains im Panel und über Telegram.
- Website Speed Test mit Servermessungen, optional CheckHost und Google PageSpeed Insights sowie Export als CSV und HTML.

### Behoben

- Alle Lighthouse-Werte werden korrekt angezeigt, auch der Wert null. Die Seiten für Speed Test und Befehlsverlauf folgen der Mini-Panel-Oberfläche.

## [1.3.5] - 2026-12-10

### Hinzugefügt

- Die V2-Oberfläche des Panels mit responsiver Navigation, fester Kopf- und Fußzeile, Tastenkürzeln sowie Logos für Dienste und Distributionen.
- Das Benachrichtigungsmenü in der Kopfzeile zeigt die letzten Aktivitäten an.
- Panel-Hostnamen für Cloudflare Tunnel und Reverse Proxys lassen sich unabhängig von der Zertifikatsinstallation festlegen.
- Panel-Zertifikate können über Cloudflare DNS-01 ausgestellt und erneuert werden. Optional werden Besucher-IP-Adressen für vertrauenswürdige Cloudflare- und Loopback-Verbindungen wiederhergestellt.

### Behoben

- Die Option für eigene Zertifikate erklärt jetzt deutlicher die Verwendung von Cloudflare Origin CA und privaten CA-Ketten.
- Die Steuerelemente für die Website-Verwaltung und die Datenbankinstallation bleiben auf Mobilgeräten bedienbar.

## [1.3.4] - 2026-12-08

### Behoben

- Die Einrichtung von HTTPS-Zertifikaten funktioniert wieder, wenn nginx die Route zur automatischen E-Mail-Konfiguration für den primären Hostnamen oder dessen www-Alias lädt.
- Die von Mini Panel erzeugte nginx-Konfiguration aktiviert HTTP/2 pro Serverblock und verwendet einheitliche TLS-Listener-Optionen.

## [1.3.3] - 2026-12-07

### Added

- Mini Panel und Webmail bieten die Oberfläche in 14 Sprachen an.
- Für MPN Mail auf Android gibt es einen HTTPS-Discovery-Endpunkt. Im Webmail-Bereich wird auf die neueste Android-APK verlinkt.

### Updated

- Webmail 1.0.6 wird mit sechs zusätzlichen Oberflächensprachen ausgeliefert.

### Changed

- Die E-Mail-Seite bekommt für MPN Mail auf Android einen eigenen Bereich oberhalb von Webmail, mit Download-Button, QR-Code für Telefone und den Einrichtungsschritten.
- README und dieses Changelog sind in allen 14 Oberflächensprachen verfügbar. Die Übersetzungen liegen im Ordner `translations/`.
- Die Update-Seite zeigt Release-Notes in der Sprache des Panels an. Fehlt eine Übersetzung, wird Englisch verwendet.

## [1.3.2] - 2026-12-07

### Fixed

- Unresponsive Bedienelemente und ungleichmäßige Touch-Flächen im mobilen Webmail-Editor behoben. Außerdem wurde die Sprachauswahl überarbeitet.
- Die Hinweise zu Mail-DNS nehmen die einzelne öffentliche IPv4-Adresse des Servers in den SPF-Eintrag der Absender-Domain auf und liefern einen SPF-Eintrag für einen separaten SMTP-HELO-Namen.
- Webmail schließt den Editor nach dem Senden, behält den Entwurf, wenn das Senden fehlschlägt, und öffnet Gesendet und andere Ordner unter ihren eigenen URLs.

### Added

- Webmail hat eine überarbeitete Anmeldeseite, einen neuen Posteingang und einen neuen Editor.
- Auf der Anmeldeseite oder im Postfach von Webmail lässt sich Vietnamesisch, Englisch oder vereinfachtes Chinesisch wählen.
- Die Fußzeile der Webmail-Anmeldeseite zeigt das Copyright von Mini Panel an.

## [1.3.1] - 2026-12-06

### Added

- Ein Tab Deployment für statische HTTPS-Sites auf Debian und Ubuntu. Eine geprüfte ZIP-Datei aus der CI wird mit einem Token pro Site hochgeladen, die Live-Version wird atomar umgeschaltet, und auf die vorherige Version lässt sich zurückrollen.
- Ein Tab PM2 zum Erkennen und Verwalten bestehender Node.js-Prozesse, die dem Website-Konto gehören.
- Das Aktivieren von Webmail pro Site auf Apache-Hybrid-Sites funktioniert jetzt. Dabei wird nur Nginx neu geladen.
- Beim Anlegen eines Postfachs wird ein starkes Passwort vorgeschlagen. Bis zu 50 Postfächer lassen sich auf einmal aus CSV, Excel XLSX oder einfachen Textlisten mit Adressen importieren.
- Das Layout zum Anlegen eines Postfachs auf dem Handy ist korrigiert. Die doppelte Einheit MB wurde aus der Quota-Beschriftung entfernt.
- Statisches Deployment unterstützt auch EL9 und EL10. Upload, HTTPS-Auslieferung, Rollback und Neustart des Dienstes wurden auf AlmaLinux 9 und 10 mit SELinux im Modus Enforcing geprüft.

## [1.3.0] - 2026-12-06

### Fixed

- Let's Encrypt HTTP-01 lieferte 403, wenn der Nginx-Worker das Statusverzeichnis des Panels nicht durchlaufen konnte. Behoben für Nginx- und Apache-Hybrid-Websites. Betroffene Installationen werden beim nächsten Zertifikatsantrag oder bei der nächsten Erneuerung repariert.

## [1.2.9] - 2026-12-06

### Added

- **30 Tage Verlauf der Serverüberwachung.** Die Überwachungsdiagramme bieten jetzt 1 Stunde, 6 Stunden, 24 Stunden, 7 Tage und 30 Tage. Messwerte werden alle 30 Sekunden erfasst. Die letzten 24 Stunden bleiben in voller Auflösung erhalten, ältere Werte werden als 5-Minuten-Mittelwerte gespeichert, um Speicherplatz zu sparen.

### Changed

- **Chinesische Willkommensseite.** Die überarbeitete Willkommensseite unterstützt jetzt vereinfachtes Chinesisch, einschließlich Erkennung der Browsersprache und Sprachumschalter.

- **Neue Willkommensseite.** Jede neue Website erhält eine überarbeitete Willkommensseite auf Vietnamesisch und Englisch. Sie zeigt die Datei, die die Seite ausliefert, die Laufzeitversion und die nächsten Schritte für diesen Website-Typ.
- **Willkommensseiten für Node.js- und Python-Websites sind jetzt echter Code.** Die Startdatei ist nun ein lesbarer Server in `.js`/`.cjs`/`.mjs` (ES-Modul bei `.mjs`) oder `.py` mit der Seite darin, statt einer HTML-Seite in einer einzigen Zeile. Dadurch wird auch das wörtliche `{{FILE}}` behoben, das auf der alten Node.js-Seite erschien.

### Fixed

- **Installation auf Ubuntu 26.04 mit älteren CPUs.** nginx.org baut sein nginx für Ubuntu 26.04 für x86-64-v3. Auf einem VPS, dessen CPU kein AVX2 hat, brach die Installation mit `nginx: CPU ISA level is lower than required` ab. Auf solchen CPUs verwendet der Installer jetzt den Ubuntu-24.04-Build desselben nginx 1.30.7. Dieser läuft auf jeder x86-64-CPU und lädt dieselben PageSpeed- und ModSecurity-Module.

## [1.2.8] - 2026-12-06

### Added

- **Apache-Hybrid für PHP-Websites.** Der PHP-Webserver lässt sich in den Einstellungen jeder Website wählen. Apache unterstützt eine eingeschränkte Menge an `.htaccess`-Regeln und läuft pro Site mit eigenem PHP-FPM-Socket und eigenem privatem Netzwerk-Namensraum. Nginx übernimmt weiterhin öffentliche Anfragen, TLS und ACME. Apache-Hybrid unterstützt Debian/Ubuntu und EL9/EL10. SELinux im Modus Enforcing wurde auf AlmaLinux 9 und 10 geprüft.
- **Apache-Status unter Services.** Der Backend- und Front-Socket-Status jeder Apache-Website wird angezeigt. Die Einstellungen lassen sich direkt aus der Liste öffnen.

### Fixed

- Die Website-Übersicht prüft den richtigen PHP-FPM-Socket für Apache und meldet den Zustand des Apache-Dienstes und des Front-Sockets.
- Backend-Wechsel verwenden getrennte PHP-FPM-Sockets, damit die Berechtigungen beim Wechsel zwischen Apache und nginx stimmen. Backups vermerken, wenn eine Site Apache benötigt.

## [1.2.7] - 2026-12-05

### Added

- **Malware-Scan (YARA).** Ein neuer Bereich auf der Sicherheitsseite durchsucht die PHP- und JavaScript-Dateien jeder Website nach typischen Mustern von Webshells und Backdoors (eval von dekodierten Payloads, aus Anfragen übernommene Befehle, bekannte Webshells, Shells und Miner in Node.js). Beim Einschalten wird `yara` installiert. Der Scan läuft jede Nacht mit der niedrigsten Priorität (ein Viertel eines Kerns, Festplatte im Leerlauf), überspringt `node_modules`, `vendor` und Dateien über 2 MB und liest nur neue oder geänderte Dateien erneut. Er meldet nur: Nichts wird gelöscht oder verändert, und ein Fund kann beiseitegelegt werden. `mpn scan status|enable|disable|run|ignore` macht dasselbe über SSH.
- **PostgreSQL.** Die Seite Services installiert PostgreSQL aus den PGDG-Repositories in der gewählten Hauptversion, neben MariaDB oder MySQL. Eine neue Datenbank zeigt an, auf welchem Server sie liegt. Das lässt sich später nicht mehr ändern. Der Server lauscht nur auf den Loopback-Adressen und akzeptiert SCRAM-Passwörter. Backups sichern und stellen PostgreSQL-Datenbanken mit `pg_dump` und `psql` wieder her.
- **Adminer für PostgreSQL.** Der Button Adminer im Tab Datenbanken einer Website öffnet Adminer 6.3.2 mit einer temporären Rolle, die nur für diese eine Datenbank gilt. Sie läuft nach 30 Minuten oder beim Abmelden ab. Das eigene Anmeldeformular von Adminer ist deaktiviert. Es nutzt das Design von Mini Panel, das auch für phpMyAdmin verwendet wird (dort gibt es ebenfalls einen Umschalter für hell und dunkel), mit dem Mini-Panel-Logo und einem Umschalter für hell und dunkel.
- **phpMyAdmin im Harbor-Design.** phpMyAdmin hat ein neues, für das Panel gestaltetes Aussehen (Harbor: Blau und Tintenschwarz mit orangefarbenem Akzent, ein dunkler seitlicher Baum, flache Tabellen und Formulare, Lucide-Icons und die Schrift Geist, die das Panel selbst ausliefert). Oben rechts gibt es einen Umschalter für hell und dunkel, der die Wahl im Browser speichert. phpMyAdmin hat keinen Löschen-Button, denn es gehört zum Datenbankserver. `mpn panel migrate` schreibt das Design auch dann neu, wenn das Panel bereits aktuell ist. `mpn panel migrate` installiert es auf bestehenden Servern.
- **Redis und Memcached pro Website.** Die Seite Services installiert die Programme. Jede Website schaltet ihren eigenen Server im Tab Übersicht ein. Er läuft unter dem Konto der Website auf einem Socket, den nur diese Website öffnen kann, mit dem Speicher, den Sie wählen (16 bis 2048 MB). Der Speicher zählt zum Anteil der Hintergrunddienste.
- **Deinstallation.** Einstellungen und `mpn uninstall -mode backup|all` entfernen das Panel und alles, was es installiert hat. Im Modus backup wird vorher jede Website nach `/root/mpn-backups-<time>` gesichert. Schlägt eine Sicherung fehl, bricht die Deinstallation ab, bevor etwas gelöscht wird.

### Changed

- PHP 7.3 und älter lassen sich auf einem Rechner mit MySQL 8 installieren. Die Installation aktiviert das alte Passwort-Plugin von MySQL (in `99-mpn_legacy.cnf`) und startet MySQL neu. Startet MySQL damit nicht, wird die Datei entfernt und MySQL erneut gestartet. Datenbankbenutzer, die vorher angelegt wurden, behalten die stärkere Anmeldung. Setzen Sie ihr Passwort im Tab Datenbanken (oder mit `mpn db passwd`) neu, dann wechseln sie zum alten Plugin. Die Seite Services weist oberhalb der PHP-Versionen darauf hin.
- Ab Tablet-Breite bricht das Hauptmenü in eine zweite Zeile um, statt Links jenseits des rechten Randes zu verstecken.
- Ab Tablet-Breite bleibt die Fußzeile unten am Bildschirm, während die Seite scrollt, wie auch die Kopfzeile oben bleibt. Der Hinweis auf neue Releases steht darüber.

## [1.2.6] - 2026-12-01

### Added

- **Anmeldung beim Speicher über den Browser.** Dropbox, OneDrive, Box, pCloud, Google Drive (rclone-Token) und andere Speicher, die sich über den Browser anmelden, brauchen auf Ihrem eigenen Rechner kein `rclone authorize` mehr. Der Tab Backups zeigt einen Anmeldelink. Nachdem Sie den Zugriff erlaubt haben, fügen Sie die Adresse (oder den Code) ein, die der Speicher zurückgibt. Das Panel verbindet sich dann und testet die Verbindung. „Eigene App verwenden“ nimmt Ihre eigene Client-ID und Ihr eigenes Client-Secret entgegen, was besser ist als die App, die alle rclone-Nutzer teilen. Ein mit `rclone authorize` erzeugtes Token lässt sich weiterhin einfügen. Eine halb abgeschlossene Anmeldung lässt sich abbrechen und läuft von selbst ab.
- **Auf diesem Server gehaltene Backups.** Ist die externe Kopie aktiv, zeigt der Tab Backups eine zweite Zahl, *Auf diesem Server behalten*, von 0 bis zur Anzahl, die im Speicher behalten wird. Backups darüber werden vom Server gelöscht, sobald die Kopie jedes Backups im Speicher vollständig geprüft wurde. Ein Backup, das sich nicht prüfen lässt, bleibt. Beim Speichern der Zahl beginnt sofort eine Kopie, sodass die älteren Backups innerhalb weniger Minuten statt erst in der nächsten Nacht verschwinden. `mpn backup local -site NAME -n 2 -apply` erledigt dasselbe über SSH.
- **Speicheranteil der Hintergrunddienste.** Alle Hintergrunddienste aller Websites zusammen dürfen höchstens 40 % des Speichers des Servers nutzen (`mpn bg limit -percent 10..90` ändert den Wert), damit Datenbank und Websites den Rest behalten. Ein Dienst ohne eigenes Limit erhält ein Viertel dieses Anteils. Der Tab Hintergrund zeigt dies als „(default)“ an.

### Changed

- Der Installer unter `mpanel.biz/install.sh` vertraut `SHA256SUMS` erst, nachdem seine minisign-Signatur mit dem Release-Schlüssel geprüft wurde. Die Prüfung läuft mit `openssl`, es wird nichts heruntergeladen. Fehlt die Signatur oder ist sie falsch, bricht die Installation ab und es wird nichts installiert. Es gibt keinen Rückfall auf die bloße Prüfsumme.
- Der Tab Backups zeigt die beiden Zahlen als Zeilen, mit dem Feld und dem Button Speichern rechts.

### Upgrade notes

- Bestehende Hintergrunddienste behalten ihre Unit-Dateien, bis sie neu geschrieben werden. Führen Sie nach dem Update einmal `mpn bg sync -all` aus (oder ändern Sie einen Dienst im Tab Hintergrund), damit Dienste ohne Limit den oben genannten Standardanteil erhalten.

## [1.2.5] - 2026-11-27

### Added

- **Website-Benutzer.** Der Administrator kann Konten anlegen, die nur ausgewählte Websites erreichen, jeweils mit einer Rolle: *view* sieht die Seiten, Dateien, Backups und Aktivitäten einer Website. *manage* ändert zusätzlich Dateien, Datenbanken, Cron-Jobs, Hintergrunddienste, WordPress und E-Mail. *full* ändert außerdem SSL, den vHost, SSH und das Terminal und stellt Backups wieder her. Unter Benutzer und Zugriff (`/users`) legen Sie Benutzer an, weisen Websites und Rollen zu, setzen ein Passwort zurück, deaktivieren, entfernen oder schalten die 2FA aus. Seiten und Schaltflächen, die ein Benutzer nicht nutzen kann, sind ausgeblendet, und das Panel lehnt die Anfrage trotzdem ab. Ein Website-Benutzer hat eine eigene 2FA und ändert sein Passwort in den Einstellungen selbst. Die Servereinstellungen bleiben beim Administrator. phpMyAdmin steht einem Website-Benutzer nur offen, wenn der Administrator es erlaubt und der Benutzer die Website verwalten darf, zu der die Datenbank gehört. Ein bereits geöffnetes phpMyAdmin-Fenster funktioniert weiter, bis der temporäre Datenbankbenutzer abläuft, 30 Minuten nach dem Öffnen. Die Aktivitäten zeigen einem Website-Benutzer nur die Ereignisse seiner Websites. `mpn web user-off NAME` deaktiviert einen Benutzer über SSH.
- **Hintergrunddienste.** Eine PHP-, Node.js- oder Python-Website kann bis zu 10 eigene langlaufende Befehle ausführen, etwa einen Queue-Worker oder einen Bot, als systemd-Dienste unter dem Konto der Site (Tab Hintergrund oder `mpn bg`). Jeder lässt sich ein- und ausschalten, neu starten und mit einem Speicherlimit versehen, und der Tab zeigt, ob er läuft. Sie werden neu geschrieben, wenn sich die PHP-, Node.js- oder Python-Version der Site ändert, und mit der Site entfernt. `mpn bg sync -site NAME` (oder `-all`) schreibt jeden Dienst aus der Datenbank neu und entfernt Übriggebliebenes.
- **Rettungsmenü.** `sudo mpn` im Terminal zeigt die Befehle, mit denen Sie wieder Zugang erhalten: Administratorpasswort zurücksetzen, 2FA ausschalten, einen Website-Benutzer deaktivieren, einen neuen Einrichtungslink erstellen, das Zertifikat des Panels ausschalten, eine Portänderung anzeigen oder abbrechen, eine Adresse entsperren, die Firewall ausschalten und das Panel neu starten. Jeder Schritt fragt nach, bevor etwas geändert wird, und gibt den ausgeführten Befehl aus. In einem Skript oder einer Pipe gibt `mpn` wie bisher seine Hilfe aus.

## [1.2.4] - 2026-11-25

### Added

- **Update-Hinweise.** Das Panel sucht selbstständig nach einem neuen Release, 30 Sekunden nach dem Start und danach alle 6 Stunden, und behält das Ergebnis über Neustarts hinweg. Gibt es ein Release, zeigt die Seite Update das Changelog aller Releases nach dem laufenden in der Sprache des Panels, mit einem Button zur Installation. Jede andere Seite zeigt unten rechts einen Hinweis, der dorthin führt. Sobald das Programm das Release ausführt, verschwindet der Hinweis. Das × im Hinweis blendet ihn in diesem Browser bis zum nächsten Release aus. „Jetzt prüfen“ fragt GitHub sofort ab.
- **PHP 5.6**, für alte Websites, die noch nicht umziehen können. Unter Debian und Ubuntu kommt es von Sury (`php5.6-*`, das Sury weiterhin patcht). Auf AlmaLinux, Rocky Linux und CentOS Stream 9 und 10 stammt es aus [mpn-packages](https://github.com/marixdev/mpn-packages/releases/tag/el-r3), gebaut mit intern eingebundenem OpenSSL 1.0.2u. Enthalten sind mysqli, PDO und die alten `mysql_*`-Funktionen, opcache, gd, curl, mbstring, xml und zip. PHP selbst hat seit Januar 2019 keine Sicherheitskorrektur für 5.6 mehr veröffentlicht. Verwenden Sie es nur für eine Website, die nicht mit 7.4 oder neuer laufen kann.
- **Datenbank-Fernzugriff.** Eine Datenbank lässt sich von ausgewählten Adressen auf Port 3306 erreichen (Datenbanken › Fernzugriff). Der Server lauscht auf allen Adressen nur, solange eine Datenbank einen Zugriff erlaubt. Die Firewall öffnet Port 3306 nur für diese Adressen, und der dafür angelegte Benutzer hat nur Rechte auf dieser Datenbank. Eine Passwortänderung gilt für alle Adressen. `mpn db remote` erledigt dasselbe über SSH.
- **Einstellungen des Datenbankservers.** Services › Datenbank › Einstellungen ändert `max_connections`, den Buffer-Pool, die Paketgröße, Zeitüberschreitungen und einige weitere Werte, jeweils innerhalb eines geprüften Bereichs. Der Server wird mit der neuen Datei neu gestartet. Startet er nicht, wird die vorherige Datei wiederhergestellt und der Server mit ihr gestartet.
- **SSL über Cloudflare-DNS.** Eine Website hinter dem Cloudflare-Proxy (orangefarbene Wolke) oder ein Name, der noch nicht hierher zeigt, kann sein Zertifikat über einen TXT-Eintrag erhalten. Geben Sie dafür im Tab SSL ein API-Token mit Zone:Read und DNS:Edit an. Das Token wird für die Erneuerungen gespeichert und ist nur für root lesbar.
- **Diesen Browser merken.** Die Anmeldeseite kann einen Browser 30 Tage angemeldet halten. Anmeldungen überdauern nun einen Neustart oder ein Update des Panels. Die Einstellungen zeigen, wie viele Browser angemeldet sind, und melden alle anderen ab. Ein neues Passwort meldet jeden Browser ab, einschließlich `mpn web passwd`.
- **Anzahl der behaltenen Backups.** Der Tab Backups einer Website legt fest, wie viele Backups aufbewahrt werden, von 1 bis 365 (bis zur Änderung 7). Das nächtliche Backup, ein manuelles Backup und die Kopie im Speicher behalten jeweils so viele; eine kleinere Zahl löscht die älteren Backups der Site sofort. `mpn backup keep -site NAME -n 3 -apply` erledigt dasselbe über SSH.

### Fixed

- Die Installation brach beim Swap-Schritt mit „fallocate failed: Text file busy“ ab, auf Rechnern, bei denen der Anbieter eine `/swapfile` angelegt hat und sie bereits benutzt. Der vorhandene Swap bleibt nun erhalten, und was fehlt, kommt in eine eigene Datei `/swapfile-mpn`. Auf einem Dateisystem ohne fallocate wird die Datei mit dd geschrieben.
- Die Erneuerung eines Zertifikats schlug bei einer Website hinter Cloudflare im Modus „Full“ mit „Always use HTTPS“ fehl. Die Zertifizierungsstelle folgte der Weiterleitung auf https, wo die Website jeden Pfad, auch die Challenge, anderswohin schickte. Der https-Server beantwortet nun `/.well-known/acme-challenge/` selbst, und die Prüfung vor einer Anfrage folgt Weiterleitungen auf demselben Namen, wie Let's Encrypt es tut.
- Der phpBB-Installer brach am Ende mit „The ../styles/prosilver/template directory does not exist“ ab. Das Panel entfernte `/install/`, sobald ein Administrator existierte, während der Installer noch daraus lief. Nun wartet das Panel, bis der Installer fertig ist.
- Im Dateieditor nahmen Strg+A außerhalb des Textes und das Kopieren aus einem Menü nur die Zeilen auf dem Bildschirm. Jetzt wird die ganze Datei erfasst.

### Upgrade notes

- Die erste Suche nach einem Release erfolgt 30 Sekunden nach dem Start des Panels. Bis dahin zeigt die Seite Update, dass noch nicht gesucht wurde.

## [1.2.3] - 2026-11-22

### Added

- **Aktivitätsprotokoll.** Eine neue Seite Aktivität hält fest, was über das Panel getan wurde: Anmeldungen, Websites, Dateien, Datenbanken, SSL, Backups, Firewall und Sicherheit, jeweils mit Zeit, Adresse, Website und Erfolg. Jede Website hat einen eigenen Tab Aktivität. Filter nach Website, Art, Adresse und Datum; CSV-Export mit bis zu 1000 Zeilen. Einträge werden 90 Tage gespeichert und ausschließlich vom Root-Helfer geschrieben. Sie lassen sich daher über das Panel weder ändern noch löschen. Passwörter, Schlüssel, Zertifikate, Dateiinhalte und was im Terminal getippt wird, werden nie geschrieben. Siehe [Aktivitätsprotokoll](https://mpanel.biz/activity/).
- **Telegram-Benachrichtigungen.** Die neue Seite Telegram sendet eine Nachricht, wenn ein Dienst stoppt, eine Website nicht mehr antwortet, CPU, Arbeitsspeicher oder Festplatte dauerhaft über einem Grenzwert liegen, sich jemand von einer neuen Adresse anmeldet, fail2ban eine Adresse sperrt, ein Backup fehlschlägt, ein Zertifikat bald abläuft oder im Aktivitätsprotokoll eine als wichtig markierte Änderung vorgenommen wird. Ein Panel ist die Zentrale und hält den Bot. Andere Server koppeln sich mit einem einmaligen Code und melden sich jede Minute. Ein Server, der 3 Minuten still bleibt, wird gemeldet. Die Benachrichtigungen laufen im eigenen Dienst `mpn-notify`, sodass sie auch während eines Neustarts oder Updates des Panels weiterlaufen. Siehe [Telegram-Benachrichtigungen](https://mpanel.biz/notify/).
- **Dienstports.** Eine neue Karte auf der Firewall-Seite verschiebt SSH, das Panel, phpMyAdmin oder das Webmail auf einen anderen Port. SSH und das Panel ändern sich in zwei Schritten: Der neue Port öffnet sich neben dem alten, und der alte schließt erst, nachdem Sie bestätigt haben, dass der neue funktioniert. Ohne Bestätigung wird nach 10 Minuten nur der alte Port wiederhergestellt. Die Firewall-Regeln und die fail2ban-Jails folgen der Änderung. `mpn port status|set|finish|cancel` erledigt dasselbe über SSH. Siehe [Firewall › Dienstports](https://mpanel.biz/firewall/#service-ports).
- **phpBB.** phpBB 3.3.19 lässt sich als Code einer neuen PHP-Website wählen. Das Panel lädt das offizielle Paket herunter, prüft seine SHA-256-Summe, legt die Datenbank an und schreibt eine nginx-Konfiguration für phpBB (`app.php`-Routen, PATH_INFO, interne Ordner gesperrt). Die Einrichtung schließen Sie im eigenen Installer von phpBB unter `/install/` ab, mit den Datenbankangaben, die die Ergebnisseite zeigt. Sobald ein Administrator existiert, schließt das Panel `/install/` und entfernt den Ordner innerhalb einer Minute.

### Fixed

- Das Terminal und der Dateimanager jeder Website schlugen auf einem Server fehl, dessen SSH auf einem anderen Port als 22 lauscht, wie es manche Anbieter einrichten. Das Panel verband sich immer mit `127.0.0.1:22`. Nun fragt es den Root-Helfer nach dem Port, auf dem sshd lauscht, behält die Antwort eine Minute und fragt erneut, wenn eine Verbindung abgelehnt wird. So wird ein später geänderter Port ohne Neustart gefunden.
- Unter Ubuntu 24.04 und neuer, wo sshd erst beim Eingang einer Verbindung durch `ssh.socket` gestartet wird, konnte die Firewall den SSH-Port nicht lesen und ließ Port 22 offen statt des echten Ports. Das sperrte auf einem Server, dessen SSH nicht auf Port 22 liegt, den Zugang aus. Das Panel liest den Port jetzt auch aus `ssh.socket`, und zwar nur während es läuft. systemd gibt auch die Adressen eines abgeschalteten Sockets aus. Auf Debian blieb daher der alte Port (22) nach einer Änderung neben dem neuen aufgelistet und offen.
- Auf AlmaLinux, Rocky Linux und CentOS Stream versah der SELinux-Schritt den Webmail-Port unabhängig vom Panel-Port immer mit der Bezeichnung 2612. Mit einem anderen Panel-Port als 2610 konnte nginx auf dem Port des Webmails nicht lauschen. Die Bezeichnung folgt nun dem Panel-Port, und beim Einschalten des Webmails wird dessen Port neu bezeichnet.

### Changed

- Ubuntu 26.04 bezieht nginx 1.30.7 nun von nginx.org, wie jedes andere unterstützte System, mit den PageSpeed- und ModSecurity-Modulen aus [mpn-packages](https://github.com/marixdev/mpn-packages/releases/tag/nginx-1.30.7-r2). Bisher blieb Ubuntus nginx 1.28.3 erhalten, das das Panel mit `apt-mark hold` festhielt. Ein festgehaltenes Paket erhält keine Sicherheitsupdates. Ein Rechner, der vor dem 18. November installiert wurde, blieb daher ohne die Korrektur für CVE-2026-123007.

### Upgrade notes

- Auf Ubuntu 26.04 ersetzt `mpn update` in einem apt-Lauf Ubuntus `nginx`, `nginx-module-pagespeed` (We-Amp) und `libnginx-mod-http-modsecurity` durch nginx 1.30.7 von nginx.org und die dafür gebauten Module. Die Websites des Panels und die Einstellungen in `/etc/nginx` bleiben erhalten. Besteht der neue nginx `nginx -t` nicht, werden die alten Pakete und apt-Dateien zurückgespielt und das Update bricht ab. Die Dateien vor der Änderung liegen unter `/var/backups/mpn-nginx-upgrade/old`.

## [1.2.2] - 2026-11-19

### Security

- nginx wechselt von 1.28.3 auf 1.30.7. Damit werden die nginx-Sicherheitshinweise vom 18. November 2026 behoben, darunter CVE-2026-123007 (Speicherbeschädigung in der HTTP/2-Flusskontrolle, erreichbar ohne Anmeldung auf jeder Website mit HTTP/2) und CVE-2026-118899. Der Zweig 1.28 erhält keine Korrektur mehr. Die PageSpeed- und ModSecurity-Module wurden für 1.30.7 neu gebaut ([nginx-1.30.7-r1](https://github.com/marixdev/mpn-packages/releases/tag/nginx-1.30.7-r1), [el-r2](https://github.com/marixdev/mpn-packages/releases/tag/el-r2)) und wie bisher per SHA-256 geprüft.

### Fixed

- `mpn update` stellte auf einem Rechner, auf dem das Admin-Konto noch nicht angelegt war, die vorherige Version wieder her. Grund: `/login` leitet den Browser dort auf `/setup` um, und die Prüfung hielt das für ein Panel, das nicht antwortet. Die Korrektur gilt für Updates ab 1.2.2.
- Die eigene Schrift des Panels (JetBrains Mono) wurde auf jeder Seite durch die Content Security Policy blockiert.

### Upgrade notes

- `mpn update` (und die Seite Update) bringt nginx auf einer mit einer früheren Version installierten Maschine auf 1.30.7, zusammen mit den Modulen, die es lädt. Die alte Konfiguration und die alten Module bleiben unter `/var/backups/mpn-nginx-upgrade/old` erhalten. Besteht der neue nginx `nginx -t` nicht, werden das alte Paket, die Module und die Festlegung zurückgespielt und das Update bricht ab. Ubuntu 26.04 behält den nginx der Distribution.

## [1.2.1] - 2026-11-18

### Fixed

- Die Seiten des Panels waren in 1.2.0 langsamer, weil rclone das Programm `mpn` auf 109 MB aufblähte und jeder Start etwa 100 ms länger dauerte. Das Panel startet `mpn` aber mehrmals für jede Seite. rclone steckt nun in einem zweiten Programm, `/usr/local/bin/mpn-cloud` (derselbe Quelltext, mit rclone gebaut). `mpn` führt es nur aus, um einen Speicher zu verbinden und Backups zu kopieren, aufzulisten oder abzurufen. `mpn` ist wieder 19 MB groß und startet auf einem Server mit 1 vCPU in 0,02 s statt in 0,18 s.
- Die Liste der externen Speicher zeigte Übersetzungsschlüssel wie `cld.kind.azureblob` für die aus rclones Liste erzeugten Speicher. Jetzt zeigt jeder seinen Namen, eine Beschreibung und einen Hinweis, und ein Suchfeld filtert die Liste.

### Changed

- Das Aktualisieren hat eine eigene Seite, **Update** im Hauptmenü, statt eines Abschnitts der Einstellungen.
- Das Panel und die Dokumentationsseite sind standardmäßig auf Englisch. Ein Browser, der Vietnamesisch oder Chinesisch anfordert, erhält diese Sprache, und das Sprachmenü schaltet weiterhin um. Alte Dokumentationsadressen unter `/en/` führen zu den neuen.

### Upgrade notes

- `mpn update`, der Button Update im Panel und der Installer holen beide Programme. Eine Maschine, die von 1.2.0 aktualisiert wurde und nur `mpn` kennt, erhält `mpn-cloud`, wenn das neue `mpn` am Ende des Updates `mpn panel migrate -apply` ausführt.

## [1.2.0] - 2026-11-18

### Added

- Aktualisieren Sie das Panel über die Oberfläche (Einstellungen, Updates) oder mit `mpn update -apply`. Die `SHA256SUMS` jedes Releases sind mit minisign signiert. Das Panel akzeptiert nur ein Release, dessen Signatur zum im Programm eingebauten Schlüssel passt. Der signierte Kommentar nennt die Version, sodass kein altes Release als neues ausgegeben werden kann. Das laufende Programm wird als `/usr/local/bin/mpn.prev` aufbewahrt und zurückgespielt, falls das Panel nach dem Update nicht antwortet.
- Externe Backup-Kopien laufen nun über rclone: Google Drive, S3 (Cloudflare R2, AWS, Wasabi …), Backblaze B2, SFTP, WebDAV (Nextcloud, ownCloud) und FTP/FTPS. Eine Verbindung wird erst gespeichert, nachdem das Panel eine Testdatei geschrieben, gelesen und gelöscht hat. Das Formular übergibt rclone nur die Felder einer festen Liste, sodass keine Option einen Befehl ausführen oder eine Datei des Rechners lesen kann.
- Eine Option, die echten Adressen der Besucher zu sehen, wenn Websites hinter Cloudflare liegen (Sicherheit oder `mpn security cloudflare -on -apply`). nginx übernimmt die Adresse aus `CF-Connecting-IP`, aber nur bei Verbindungen aus den veröffentlichten Netzen von Cloudflare. Standardmäßig ist sie aus.
- Die Installation von MariaDB oder MySQL installiert auch phpMyAdmin, sodass der Tab Datenbanken es sofort öffnen kann.
- `mpn panel migrate` bringt einen mit einer älteren Version installierten Rechner auf die Konfiguration, die eine Neuinstallation schreibt. Der Installer und `mpn update` führen es aus.

### Changed

- Das Panel lauscht auf dem Unix-Socket `/run/mpn-web/web.sock`, den systemd anlegt und hält (`mpn-web.socket`), statt auf `127.0.0.1:8780`. Nur nginx und phpMyAdmin (Gruppe `mpn-front`) können sich verbinden. Der Socket bleibt bestehen, während das Panel neu startet, sodass kein anderes Programm seinen Platz einnehmen kann. Die Client-Adresse in `X-Real-IP` wird nur vertraut, wenn das Panel auf diesem Socket lauscht.
- Neue Node.js- und Python-Websites (Debian, Ubuntu) lauschen auf dem Unix-Socket `/run/mpn-app/<site>/app.sock` und öffnen keinen TCP-Port. Nur nginx kann sich verbinden. Der Socket-Pfad steht in `SOCKET`, und `PORT` enthält denselben Pfad, weil `listen(process.env.PORT)` in Node.js einen Pfad akzeptiert. Ein leeres Portfeld bedeutet den Socket. Eine Portnummer lässt die App wie bisher auf `127.0.0.1` lauschen. Bestehende Websites behalten ihren Port. Auf der RHEL-Familie verwenden Apps weiterhin einen Port.
- Die Einrichtungsseite `/setup` öffnet sich nur mit einem Link, der einen einmaligen Schlüssel enthält. Der Installer gibt ihn aus, die SSH-Anmeldemeldung zeigt ihn, bis das Konto existiert, und `mpn web setup-link` gibt ihn erneut aus. Früher legte an, wer `/setup` zuerst öffnete, das Konto an.
- Node.js wird nur installiert, wenn `SHASUMS256.txt` eine gültige Signatur eines Node.js-Releasers trägt. Die Prüfung erfolgt mit `gpgv` gegen 29 in mpn eingebaute Schlüssel. Daher können weder nodejs.org noch ein Spiegel die Schlüssel auswählen. `gpgv` gehört zu den Basispaketen.
- Das MANIFEST eines Backups enthält die SHA-256 jeder Datei und ein HMAC, das mit dem eigenen Schlüssel des Rechners erstellt wurde (`/etc/mpn/backup.key`, Modus 0600). Ein aus einem externen Speicher geladenes Backup muss von diesem Rechner signiert sein, und jede Datei muss ihrer Summe entsprechen.
- Ein handgeschriebener vHost darf nicht außerhalb von `/var/log/mpn/sites/<site>/` loggen. Direktiven, die Dateien lesen oder den ganzen Rechner betreffen (`include`, `load_module`, `ssl_certificate` außerhalb der Zertifikatsordner der Site, `*_temp_path`, `*_cache_path`, `user`, `pid` …), werden abgelehnt. nginx öffnet Logdateien als root, bevor es zum Worker-Konto wechselt.
- Laravel erhält `DB_HOST=localhost` (über den Unix-Socket), wie WordPress und CodeIgniter es bereits bekamen.
- Der QR-Code für die Zwei-Faktor-Anmeldung wird vom eigenen Code des Panels gezeichnet und ersetzt die nicht mehr gepflegte Bibliothek go-qrcode.
- Befehle und Vorgänge, die als root laufen, legen Ordner innerhalb des Homes einer Site über offene Ordner-Deskriptoren an und folgen nie symbolischen Links. Das Konto der Site kann daher nicht über einen Symlink auf eine andere Datei zeigen lassen, die root gehört.
- Eine Datenbank lässt sich nicht mit einem Namen anlegen, der enger zu einer anderen Site gehört (zum Beispiel `blog_shop`, wenn eine Site `blog-shop` existiert).
- Warten zu viele Anmeldungen auf das Hashen eines Passworts, antwortet das Panel sofort mit 429, statt sie einzureihen. So kann ein Schwall von Passwort-Rateversuchen nicht die gesamte CPU belegen.
- Der öffentliche Quelltext enthält die Tests, und GitHub Actions führt bei jedem Push gofmt, vet, die Tests und govulncheck aus.

### Upgrade notes

- Mit 1.1.x erstellte Backups sind nicht signiert und lassen sich daher nicht mehr aus einem externen Speicher laden. Auf dem Rechner gespeicherte Backups lassen sich wie bisher wiederherstellen.
- Eine Site, deren handgeschriebener vHost `include` verwendet oder anderswo loggt, meldet bei der nächsten Anwendung einen Fehler, bis dieser Teil korrigiert ist.

## [1.1.1] - 2026-11-14

### Fixed

- Backups archivieren nun den ganzen Ordner `htdocs`, wenn das Web-Root darunter liegt, etwa `htdocs/public` für Laravel, Flarum oder Symfony. Bisher enthielt ein Backup nur `public/` und fehlten `config.php`/`.env`, `storage` (hochgeladene Dateien) und `vendor`. Die Site ließ sich deshalb nach einer Wiederherstellung nicht mehr starten. Sites, deren Web-Root `htdocs` selbst ist, bleiben unverändert.
- Das MANIFEST dieser Backups hat eine neue Zeile `files_root=htdocs`, auf die sich die Wiederherstellung stützt. Ältere Backups (die nur das Web-Root enthalten) werden weiterhin wie bisher in das Web-Root entpackt. mpn 1.1.0 und älter kann das neue MANIFEST nicht lesen, daher aktualisieren Sie vor einer Wiederherstellung neuer Backups.

## [1.1.0] - 2026-11-13

### Added

- Läuft auf AlmaLinux, Rocky Linux und CentOS Stream 9 und 10, auf x86_64 und arm64. Nginx 1.28.3 stammt von nginx.org und wird mit `dnf versionlock` festgehalten. PHP 7.4 und neuer kommt von Remi (mit EPEL). PHP 7.0 bis 7.3, das ModSecurity-Modul und OWASP CRS 4.25.2 kommen aus dem Release [el-r1](https://github.com/marixdev/mpn-packages/releases/tag/el-r1) von mpn-packages. PageSpeed stammt aus dem Release [nginx-1.28.3-r3](https://github.com/marixdev/mpn-packages/releases/tag/nginx-1.28.3-r3). Jeder Download wird gegen eine festgelegte SHA-256 geprüft.
- MariaDB kommt von rpm.mariadb.org und MySQL von repo.mysql.com. Die Signaturschlüssel beider Repositories werden anhand des Fingerabdrucks geprüft. EL10 bietet nur MySQL 8.4.
- SELinux bleibt aktiv. Das Panel vergibt Labels für Website-Ordner, Logs, PHP-FPM-Sockets, die venvs von Python-Websites, Node.js, Postfächer und den Panel-Port und schaltet `httpd_can_network_connect` ein, damit Websites ihre Datenbanken und externe Dienste erreichen.
- Der Installer schaltet firewalld aus, weil das Panel die Firewall mit nftables verwaltet.
- Mail auf der RHEL-Familie: Postfach-Passwörter werden mit bcrypt (`BLF-CRYPT`) gehasht, weil Dovecot dort kein argon2 hat. OpenDKIM lauscht auf Port 8891 am Loopback, weil die SELinux-Richtlinie Postfix die Verbindung zu seinem Socket nicht erlaubt.

### Changed

- Die nginx-Module liegen nun im Repository mpn-packages (zuvor mpn-nginx-modules; die alte Adresse leitet dorthin weiter).

## [1.0.3] - 2026-11-13

### Added

- Läuft auf ARM-Rechnern (arm64, aarch64). Der Installer erkennt aarch64 und lädt `mpn_linux_arm64`. Die PageSpeed- und ModSecurity-Module für arm64 kommen aus dem Release [nginx-1.28.3-r2](https://github.com/marixdev/mpn-packages/releases/tag/nginx-1.28.3-r2) (auf den ARM-Runnern von GitHub gebaut, SHA-256 je Betriebssystem und Architektur festgelegt). Das Webmail wechselt zu [mpn-mail 1.0.2](https://github.com/marixdev/mpn-mail/releases/tag/v1.0.2), das einen Build `mpn-mail_linux_arm64` hat.
- Beim Einschalten von Mail werden vorhandene Mailserver entfernt, die Port 25 belegen würden (Exim, Sendmail, OpenSMTPD), bevor Postfix installiert wird. Das Panel bittet nicht mehr darum, sie von Hand zu entfernen.

### Fixed

- Mail lässt sich auf Debian 13 (und Ubuntu 26.04) einschalten. Das Panel erkennt Dovecot 2.4 und schreibt `dovecot.conf` in der neuen Syntax (`dovecot_config_version`, `mail_driver`, das Kontingent `quota_storage_size`). Dovecot 2.3 behält die alte Konfiguration.
- Der Schritt mit den Basispaketen installiert und aktiviert `cron`. Einige Debian-13-Images enthalten es nicht, daher konnte der Tab Cron keine Aufgabe ausführen.

## [1.0.2] - 2026-11-12

### Added

- Der Dateimanager hat Ausschneiden, Kopieren und Einfügen, im Rechtsklick-Menü, in der Leiste bei mehreren ausgewählten Einträgen und mit Strg+X, Strg+C, Strg+V. Ausgeschnittene oder kopierte Einträge werden pro Website im geöffneten Browser-Tab gemerkt, sodass Sie einen anderen Ordner öffnen und dort einfügen können. Ein Rechtsklick auf einen Ordner fügt in diesen Ordner ein.
- Beim Kopieren in den Ordner des Originals heißt die Kopie `name (copy).ext`, `name (copy 2).ext` und so weiter. Kopien behalten die Rechte des Originals. Links und Spezialdateien werden übersprungen.

### Safety

- Einfügen überschreibt nie etwas. Existiert ein Name im Zielordner bereits, wird weder verschoben noch kopiert. Ein Ordner lässt sich nicht in sich selbst oder einen seiner Unterordner einfügen, und nichts kann das Home-Verzeichnis der Website verlassen.

## [1.0.1] - 2026-11-12

### Added

- Vereinfachte chinesische Oberfläche (`zh`), neben Vietnamesisch und Englisch. Wählen Sie sie mit dem Sprachbutton in der oberen Leiste, auch auf der Anmeldeseite und unter `/setup`. Beim ersten Besuch wählt das Panel nach dem `Accept-Language` des Browsers.
- Der Schriftstapel ergänzt PingFang SC, Microsoft YaHei und Noto Sans CJK SC, weil JetBrains Mono keine chinesischen Schriftzeichen hat.

### Changed

- Webmail wechselt zu [mpn-mail 1.0.1](https://github.com/marixdev/mpn-mail/releases/tag/v1.0.1), das Chinesisch unterstützt und der Sprache des Panels folgt.
- Die Beschreibungen der PHP-Einstellungen im Tab Übersicht folgen nun der gewählten Sprache. Bisher waren sie immer auf Vietnamesisch.
- Das README gibt es nun auch auf Englisch und Chinesisch ([README.zh.md](README.zh.md)), mit einer Tabelle der zugehörigen Repositories (mpn-mail, mpn-nginx-modules).

## [1.0.0] - 2026-11-12

Erste Veröffentlichung: PHP-, Node.js-, Python-, statische und Proxy-Websites; Let's-Encrypt-SSL; MariaDB/MySQL und phpMyAdmin; E-Mail und das Webmail mpn-mail 1.0.0; Backups; Firewall, ModSecurity, fail2ban, 2FA; Überwachung; vietnamesische und englische Oberfläche.

[1.2.0]: https://github.com/marixdev/mini-panel/compare/v1.1.1...v1.2.0
[1.1.1]: https://github.com/marixdev/mini-panel/compare/v1.1.0...v1.1.1
[1.1.0]: https://github.com/marixdev/mini-panel/compare/v1.0.3...v1.1.0
[1.0.3]: https://github.com/marixdev/mini-panel/compare/v1.0.2...v1.0.3
[1.0.2]: https://github.com/marixdev/mini-panel/compare/v1.0.1...v1.0.2
[1.0.1]: https://github.com/marixdev/mini-panel/compare/v1.0.0...v1.0.1
[1.0.0]: https://github.com/marixdev/mini-panel/releases/tag/v1.0.0
