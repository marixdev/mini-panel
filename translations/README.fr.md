<p align="center"><img src="../logo.svg" alt="Mini Panel" width="72"></p>

<h1 align="center">Mini Panel</h1>

<p align="center">
Panneau de contrôle d'hébergement léger pour petits VPS, écrit en Go. Un seul binaire, qui fonctionne bien sur une machine 1 vCPU / 256 MiB de RAM.<br>
<a href="https://mpanel.biz">mpanel.biz</a> · <a href="https://mpanel.biz/install/">Installation</a> · <a href="https://github.com/marixdev/mini-panel/releases">Versions</a> · <a href="https://demo.mpanel.biz">Démo</a> · <a href="https://t.me/minipanelbiz">Telegram</a>
</p>

<p align="center"><a href="../README.md">English</a> · <a href="README.vi.md">Tiếng Việt</a> · <a href="README.zh.md">简体中文</a> · <a href="README.ja.md">日本語</a> · <a href="README.ko.md">한국어</a> · <a href="README.de.md">Deutsch</a> · <b>Français</b> · <a href="README.es.md">Español</a> · <a href="README.pt.md">Português (Brasil)</a> · <a href="README.id.md">Bahasa Indonesia</a> · <a href="README.ru.md">Русский</a> · <a href="README.tr.md">Türkçe</a> · <a href="README.th.md">ไทย</a> · <a href="README.fil.md">Filipino</a></p>

---

## Installation

Connectez-vous au VPS en root et exécutez :

```sh
curl -fsSL https://mpanel.biz/install.sh | sh
```

L’installateur vérifie la signature minisign de SHA256SUMS et la somme du programme. PHP, Node.js et bases sont facultatifs.

Nginx 1.30.9 sur toutes les familles. PageSpeed sur Debian/Ubuntu, EL et Alpine amd64/arm64 avec le profil mémoire complet (512 MiB nominaux ou plus) ; ModSecurity facultatif. Conserver SELinux en mode enforcing.

À la fin de l'installation, ouvrez le lien de configuration affiché (`https://<IP>:2610/setup?t=…`) pour créer le compte administrateur. Ce lien contient une clé à usage unique et reste valide tant que le compte n'existe pas. `mpn web setup-link` l'affiche à nouveau.

Options : `MPN_VERSION=1.0.2` installe une version fixe, `MPN_PANEL_PORT=2610` modifie le port du panneau.

**Systèmes d'exploitation :** Ubuntu 22.04, 24.04, 26.04, Debian 12, 13, et AlmaLinux, Rocky Linux, CentOS Stream 9, 10, sur x86_64 ou arm64 (aarch64). Sur la famille RHEL, SELinux reste activé et firewalld est désactivé (le panneau gère le pare-feu avec nftables).


## Support et limites de 1.5.0

- 256 Mio de RAM au minimum ; 512 Mio recommandés. À 256 Mio, sites statiques, proxy inverse, PHP et CLI SQLite ; gestion des bases, services lourds et applications en arrière-plan masqués. 128 Mio non pris en charge officiellement.
- Alpine Linux 3.25 (amd64/arm64) utilise OpenRC et des paquets musl natifs. HTTPS du panneau sur 2610 fixe ; publication web (80/443) activée par défaut, SSH/SFTP distinct. MySQL absent sur Alpine ; MariaDB, PostgreSQL et Valkey (protocole Redis) sur le profil complet.
- Correction de la détection RAM sous systemd : les limites par processus ne masquent plus les fonctionnalités à tort.
- Nginx 1.30.9 sur toutes les familles. PageSpeed sur Debian/Ubuntu, EL et Alpine amd64/arm64 avec le profil mémoire complet (512 MiB nominaux ou plus) ; ModSecurity facultatif. Conserver SELinux en mode enforcing.
- PHP 5.6, 7.0–7.4, 8.0–8.5 et Node.js 18/20/22/24/26 ; anciennes versions pour compatibilité uniquement. Vue d’ensemble → extensions PHP : réglages par site ; ionCube préparé si compatible, désactivé jusqu’à activation. Modules intégrés ou indisponibles non commutables.
- SQLite facultatif, sans daemon. Installer dans Services ; sur le profil complet, Site → Bases de données crée, supprime et gère des fichiers privés hors racine web. Modifier lignes/tables, importer/exporter JSON, CSV et SQL INSERT littéral (100 lignes / 64 Kio par import ; export paginé). Pas de SQL arbitraire ni de dump complet ; utiliser les sauvegardes signées.
- Paramètres du compte : TOTP à la connexion uniquement ou pour les actions sensibles choisies, modifiable. Les droits délégués ne sont pas réutilisés après recréation. Configuration nginx brute réservée aux administrateurs globaux ; tickets de navigateur de BD limités et expirants.
- Sauvegardes avec instantanés SQLite cohérents via WAL ; restauration sans écraser un ID existant. Sur Alpine, agent DNS séparé sous OpenRC ; DNS autoritatif exige TCP et UDP 53.

- Alpine 3.25 : installer curl avec `apk add curl` si nécessaire. Les sites sont publics par défaut en IPv4 et IPv6 (80/443) ; autoriser ces ports dans le pare-feu du fournisseur. Le port du panneau reste 2610. Sauvegarder avant la mise à jour ; le retour au binaire précédent ne restaure pas toutes les données. Alpine permet de désinstaller Mini Panel via la page de mise à jour ou `mpn uninstall`, avec sauvegarde préalable facultative des sites. Exporter séparément les données de messagerie et DNS.
- Les services systemd en arrière-plan, les vHosts bruts et les instructions de journaux systemd concernent Debian/Ubuntu et EL, pas Alpine. Sur Alpine, utiliser les journaux disponibles du site. Seuls les administrateurs globaux peuvent modifier les vHosts bruts.
- Le profil complet Alpine (512 MiB nominaux ou plus) prend en charge le gestionnaire WordPress et les applications PHP en un clic sur Nginx ou Apache hybride, avec PHP natif ou compilé selon les minima (WordPress ≥7.4; Laravel/Yii ≥8.2; CodeIgniter/CakePHP ≥8.1; phpBB ≥7.2). PHP 8.1/8.2 utilisent un module intl vérifié au besoin. 1 GiB est recommandé pour Composer. Les anciennes versions PHP servent à la compatibilité ; les contrôles de sécurité restent actifs. SSH/SFTP s’active séparément par site.

[ionCube](https://github.com/marixdev/mini-panel/blob/main/docs/ioncube-compatibility.md)


## Fonctionnalités

- **Sites web :** PHP 5.6 et 7.0 à 8.5 (un pool PHP-FPM par site), Node.js 18 à 24, Python, sites statiques et proxys inverses. Chaque site dispose de son propre compte système, de son domaine, de SSH/SFTP, d'un gestionnaire de fichiers, d'un terminal web, de cron, de journaux et d'un vHost modifiable (vérifié avec `nginx -t` avant chargement).
- **Installateur d'applications :** WordPress, Laravel, CodeIgniter 4, CakePHP, Yii 2, ainsi qu'un gestionnaire WordPress (mises à jour, extensions, thèmes).
- **SSL :** Let's Encrypt avec une vérification DNS préalable et renouvellement automatique, certificats personnalisés, génération de CSR. Le panneau possède aussi son propre certificat.
- **Bases de données :** MariaDB ou MySQL, un utilisateur par base, phpMyAdmin qui se connecte avec un compte temporaire.
- **E-mail** (désactivé par défaut) : Postfix, Dovecot, OpenDKIM. Les domaines, boîtes aux lettres et alias se gèrent dans chaque site web, avec des enregistrements MX/SPF/DKIM/DMARC prêts à être ajoutés directement dans Cloudflare. Le webmail [mpn-mail](https://github.com/marixdev/mpn-mail) s'arrête lorsque personne ne l'utilise.

  Ouvrez **Site web → E-mail**. Le formulaire de nouvelle boîte aux lettres propose un mot de passe généré que vous pouvez remplacer. Pour créer jusqu'à 50 boîtes d'un coup, importez un fichier CSV en UTF-8, un classeur Excel `.xlsx` ou un fichier TXT en UTF-8 (256 Kio maximum). Le CSV et la première feuille d'Excel utilisent l'ordre `address,password,quota_mb`. Le TXT contient une adresse par ligne. Utilisez les adresses complètes du domaine de messagerie du site, ou des noms locaux comme `support`. Laissez le mot de passe vide pour en générer un. Copiez les mots de passe générés depuis le résultat avant de quitter la page.
- **Sauvegardes :** chaque nuit, 7 conservées, restauration depuis l'interface, copie hors site via rclone vers Google Drive, S3 (Cloudflare R2, AWS, Wasabi), Backblaze B2, SFTP, WebDAV ou FTP. Chaque MANIFEST est signé avec la clé propre à la machine.
- **Sécurité :** pare-feu nftables qui ne peut pas bloquer SSH ni le port du panneau, ModSecurity avec OWASP CRS, fail2ban, connexion en deux étapes (TOTP), adresses réelles des visiteurs derrière Cloudflare.
- **Supervision :** CPU, mémoire, charge, réseau, disque et état des services sur 24 heures.
- **Mises à jour :** depuis **Mise à jour** dans le menu principal ou avec `mpn update -apply`. Une version n'est installée que si sa signature correspond à la clé intégrée au programme.
- **Interface** en 14 langues (anglais, vietnamien, chinois simplifié, japonais, coréen, allemand, français, espagnol, portugais du Brésil, indonésien, russe, turc, thaï, filipino), en mode clair et sombre.

## Fonctionnement

- `mpn web` sert l'interface avec un utilisateur sans droits root. Il écoute sur le socket Unix `/run/mpn-web/web.sock`, que systemd conserve et que seuls nginx et phpMyAdmin peuvent ouvrir, et il se place derrière nginx avec TLS.
- Les applications Node.js et Python écoutent sur leur propre socket Unix (`/run/mpn-app/<site>/app.sock`, chemin donné dans `SOCKET` et `PORT`), accessible uniquement par nginx. Sur la famille RHEL, elles écoutent sur un port de `127.0.0.1`.
- `mpn root` est un assistant qui s'exécute en root. Il écoute sur un socket Unix et n'accepte qu'une liste fixe d'opérations. Chaque valeur est revérifiée avant de devenir un argument de ligne de commande, et aucun shell n'intervient.
- Les mots de passe, clés privées et certificats passent par l'entrée standard, jamais par les arguments, les journaux ou la base de données.
- Chaque modification de la machine est un plan d'étapes. Par défaut, il est seulement affiché, et il s'exécute avec `-apply`. Si `nginx -t` ou une étape échoue, les anciens fichiers sont restaurés.
- nginx est fixé à 1.30.9 sur tous les systèmes (depuis nginx.org, verrouillé avec `apt-mark hold` ou `dnf versionlock`), donc `apt upgrade` ou `dnf upgrade` ne casse pas les modules compilés pour cette version ([mpn-packages](https://github.com/marixdev/mpn-packages)). Chaque téléchargement est comparé à un SHA-256 inscrit dans le code source, et les versions de Node.js doivent aussi porter une signature valide d'un responsable des publications Node.js.
- Les données du panneau sont dans SQLite, `/var/lib/mpn/mpn.db`, mode 0600.

## Dépôts associés

Le panneau télécharge ces composants depuis leurs versions publiées et vérifie le SHA-256 épinglé dans le code source :

| Dépôt | Utilisé par le panneau pour | Épinglé dans |
|---|---|---|
| [marixdev/mpn-mail](https://github.com/marixdev/mpn-mail) | Webmail sur `/webmail/` (un lilmail personnalisé) | `internal/mail/webmail.go` |
| [marixdev/mpn-packages](https://github.com/marixdev/mpn-packages) | Modules PageSpeed et ModSecurity compilés pour nginx 1.30.9 ; PHP 5.6 et 7.0 à 7.3 et l'OWASP CRS pour AlmaLinux, Rocky Linux, CentOS Stream | `internal/installer/nginx.go`, `internal/installer/el.go` |

## Ligne de commande

```
mpn version | update | tune | plan | site | db | backup | cron | firewall | security | panel | cloud | app | wp | mail | services | root | web
```

Ajoutez `-h` après une sous-commande pour voir ses options. Les commandes qui modifient la machine n'affichent que ce qu'elles feraient, sauf si `-apply` est donné. Mot de passe oublié : `mpn web passwd`. Application d'authentification perdue : `mpn web 2fa-off`.

| Élément | Emplacement |
|---|---|
| Binaire | `/usr/local/bin/mpn`, et `/usr/local/bin/mpn-cloud` (le même programme avec rclone, pour les copies hors site) |
| Base de données du panneau | `/var/lib/mpn/mpn.db` |
| Certificats de chaque site | `/etc/mpn/certs/<site>/` |
| Journaux nginx de chaque site | `/var/log/mpn/sites/<site>/` |
| Sauvegardes | `/var/backups/mpn/<site>/<time>/` |
| Clé de signature des sauvegardes | `/etc/mpn/backup.key` |
| Services | `mpn-root`, `mpn-web.socket`, `mpn-web`, `mpn-renew.timer`, `mpn-backup.timer` |

## Compilation à partir des sources

Nécessite Go 1.27 ou plus récent :

```sh
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -o mpn ./cmd/mpn
```

Lancez les tests avec `go test ./...`. La CI exécute gofmt, vet, les tests et govulncheck à chaque push ([ci.yml](../.github/workflows/ci.yml)). Les versions sont compilées et signées par GitHub Actions lorsqu'une étiquette `v*` est poussée ([release.yml](../.github/workflows/release.yml)). Les notes de version proviennent de la section de cette version dans [CHANGELOG.md](../CHANGELOG.md). Après modification des modèles dans `internal/web`, recompilez le CSS avec Tailwind v4 : `tailwindcss -i assets/input.css -o assets/app.css --minify`. L'éditeur CodeMirror est compilé dans `tools/editor`.

## Licence

Mini Panel est publié sous la [GNU General Public License v3.0](../LICENSE). Les bibliothèques tierces et leurs licences sont listées dans [NOTICE](../NOTICE).
