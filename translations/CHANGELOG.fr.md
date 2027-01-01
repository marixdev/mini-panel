# Journal des modifications

Toutes les modifications notables de Mini Panel sont consignées ici. Les numéros de version suivent le [Versionnement sémantique](https://semver.org/lang/fr/).

Traduit de [CHANGELOG.md](../CHANGELOG.md) (anglais). Autres langues : [English](../CHANGELOG.md) · [Tiếng Việt](CHANGELOG.vi.md) · [简体中文](CHANGELOG.zh.md) · [日本語](CHANGELOG.ja.md) · [한국어](CHANGELOG.ko.md) · [Deutsch](CHANGELOG.de.md) · **Français** · [Español](CHANGELOG.es.md) · [Português (Brasil)](CHANGELOG.pt.md) · [Bahasa Indonesia](CHANGELOG.id.md) · [Русский](CHANGELOG.ru.md) · [Türkçe](CHANGELOG.tr.md) · [ไทย](CHANGELOG.th.md) · [Filipino](CHANGELOG.fil.md)

## [Unreleased]

## [1.5.0] - 2027-01-01

- 256 Mio de RAM au minimum ; 512 Mio recommandés. À 256 Mio, sites statiques, proxy inverse, PHP et CLI SQLite ; gestion des bases, services lourds et applications en arrière-plan masqués. 128 Mio non pris en charge officiellement.
- Alpine Linux 3.25 (amd64/arm64) utilise OpenRC et des paquets musl natifs. HTTPS du panneau sur 2610 fixe ; publication web (80/443) activée par défaut, SSH/SFTP distinct. MySQL absent sur Alpine ; MariaDB, PostgreSQL et Valkey (protocole Redis) sur le profil complet.
- Correction de la détection RAM sous systemd : les limites par processus ne masquent plus les fonctionnalités à tort.
- Nginx 1.30.9 sur toutes les familles. PageSpeed sur Debian/Ubuntu, EL et Alpine amd64/arm64 avec le profil mémoire complet (512 MiB nominaux ou plus) ; ModSecurity avec OWASP CRS sur les trois familles, installé automatiquement lors de son activation sur Alpine avec le profil complet. Conserver SELinux en mode enforcing.
- PHP 5.6, 7.0–7.4, 8.0–8.5 et Node.js 18/20/22/24/26 ; anciennes versions pour compatibilité uniquement. Vue d’ensemble → extensions PHP : réglages par site ; ionCube préparé si compatible, désactivé jusqu’à activation. Modules intégrés ou indisponibles non commutables.
- SQLite facultatif, sans daemon. Installer dans Services ; sur le profil complet, Site → Bases de données crée, supprime et gère des fichiers privés hors racine web. Modifier lignes/tables, importer/exporter JSON, CSV et SQL INSERT littéral (100 lignes / 64 Kio par import ; export paginé). Pas de SQL arbitraire ni de dump complet ; utiliser les sauvegardes signées.
- Paramètres du compte : TOTP à la connexion uniquement ou pour les actions sensibles choisies, modifiable. Les droits délégués ne sont pas réutilisés après recréation. Configuration nginx brute réservée aux administrateurs globaux ; tickets de navigateur de BD limités et expirants.
- Sauvegardes avec instantanés SQLite cohérents via WAL ; restauration sans écraser un ID existant. Sur Alpine, agent DNS séparé sous OpenRC ; DNS autoritatif exige TCP et UDP 53.

- Alpine 3.25 : installer curl avec `apk add curl` si nécessaire. Les sites sont publics par défaut en IPv4 et IPv6 (80/443) ; autoriser ces ports dans le pare-feu du fournisseur. Le port du panneau reste 2610. Sauvegarder avant la mise à jour ; le retour au binaire précédent ne restaure pas toutes les données. Alpine permet de désinstaller Mini Panel via la page de mise à jour ou `mpn uninstall`, avec sauvegarde préalable facultative des sites. Exporter séparément les données de messagerie et DNS.
- Les services systemd en arrière-plan, les vHosts bruts et les instructions de journaux systemd concernent Debian/Ubuntu et EL, pas Alpine. Sur Alpine, utiliser les journaux disponibles du site. Seuls les administrateurs globaux peuvent modifier les vHosts bruts.
- Le profil complet Alpine (512 MiB nominaux ou plus) prend en charge le gestionnaire WordPress et les applications PHP en un clic sur Nginx ou Apache hybride, avec PHP natif ou compilé selon les minima (WordPress ≥7.4; Laravel/Yii ≥8.2; CodeIgniter/CakePHP ≥8.2; phpBB ≥7.2). PHP 8.1/8.2 utilisent un module intl vérifié au besoin. 1 GiB est recommandé pour Composer. Les anciennes versions PHP servent à la compatibilité ; les contrôles de sécurité restent actifs. SSH/SFTP s’active séparément par site.

[ionCube](https://github.com/marixdev/mini-panel/blob/main/docs/ioncube-compatibility.md)

## [1.4.1] - 2026-12-27

- Installation automatique de BIND9 et prise en charge du DNS local primaire sur AlmaLinux, Rocky Linux, CentOS Stream et RHEL. Le service utilise les paquets RPM natifs et les contextes SELinux sans modifier les configurations Debian et Ubuntu existantes.
- Correction des permissions des fichiers de zone BIND avec un umask restrictif, y compris après l’enregistrement d’un agent DNS.

## [1.4.0] - 2026-12-23

### Ajouté

- DNS faisant autorité optionnel avec BIND9, zones primaires et secondaires. Le menu DNS conserve Cloudflare et DNS local dans des onglets distincts. Un agent DNS autonome prend en charge les serveurs secondaires Debian et de la famille RHEL, sans panneau web.
- Installation et association des agents DNS secondaires depuis le panneau via SSH, avec confirmation de l’empreinte de l’hôte et progression en direct. Vérification de la synchronisation en comparant les numéros de série SOA faisant autorité.
- Amélioration des listes de zones DNS locales et de la gestion des enregistrements sur mobile.

## [1.3.9] - 2026-12-20

### Ajouté

- Les administrateurs peuvent changer le type d’un site existant depuis la vue d’ensemble, parmi tous les types pris en charge. Mini Panel conserve le compte et les données du site et rétablit la configuration précédente si la conversion échoue.

## [1.3.8] - 2026-12-14

### Ajouté

- Nouveau type de site Go / binaire Linux avec service systemd et proxy inverse nginx.

### Sécurité

- Mise à jour de Go et des dépendances d’exécution vers des versions corrigées.

## [1.3.7] - 2026-12-12

- La configuration de Cloudflare DNS et le test de vitesse du site sont traduits dans toutes les langues du panneau.

## [1.3.6] - 2026-12-11

### Ajouts

- Le Terminal du site web propose des commandes enregistrées et un historique des commandes réservé aux administrateurs. L'historique est conservé jusqu'à 72 heures.
- Gestion partagée du DNS Cloudflare, recherche d'enregistrement de domaine et alertes d'expiration de domaine dans le panneau et sur Telegram.
- Website Speed Test avec mesures depuis le serveur, CheckHost et Google PageSpeed Insights en option, et export CSV et HTML.

### Correctifs

- Tous les scores Lighthouse s'affichent correctement, y compris zéro, et les pages du test de vitesse et de l'historique des commandes suivent l'interface de Mini Panel.

## [1.3.5] - 2026-12-10

### Ajouts

- Nouvelle interface V2 du panneau avec navigation adaptative, en-tête et pied de page fixes, raccourcis clavier et logos des services et distributions.
- Le menu de notifications de l'en-tête affiche l'activité récente.
- Noms d'hôte du panneau pour Cloudflare Tunnel et les reverse proxies, indépendamment de l'installation des certificats.
- Émission et renouvellement des certificats du panneau via Cloudflare DNS-01, avec restauration facultative des adresses IP des visiteurs pour les connexions Cloudflare et loopback de confiance.

### Correctifs

- L'option de certificat personnalisé est clarifiée pour Cloudflare Origin CA et les chaînes d'AC privées.
- Les commandes de gestion des sites web et d'installation des bases de données restent accessibles sur mobile.

## [1.3.4] - 2026-12-08

### Correctifs

- Correction de la configuration des certificats HTTPS lorsque nginx charge la route de configuration automatique de la messagerie pour le nom d’hôte principal ou son alias www.
- La configuration nginx générée active HTTP/2 dans chaque bloc serveur et utilise des options d’écoute TLS cohérentes.

## [1.3.3] - 2026-12-07

### Ajouts

- Proposer 14 langues d'interface dans Mini Panel et le webmail.
- Ajouter un point de terminaison de découverte HTTPS pour MPN Mail sur Android, et un lien vers la dernière APK Android depuis la section webmail.

### Mises à jour

- Inclure le webmail 1.0.6 avec six langues d'interface supplémentaires.

### Modifications

- La page E-mail donne à MPN Mail pour Android sa propre section, au-dessus du webmail, avec un bouton de téléchargement, un code QR pour les téléphones et les étapes de configuration.
- Le README et ce journal sont disponibles dans les 14 langues d'interface. Les traductions se trouvent dans le dossier `translations/`.
- La page Mise à jour affiche les notes de version dans la langue du panneau, avec l'anglais en repli.

## [1.3.2] - 2026-12-07

### Corrections

- Corriger les commandes qui ne réagissaient pas et les zones tactiles inégales dans le compositeur du webmail mobile, et actualiser le sélecteur de langue.
- Les indications DNS du courrier incluent l'unique adresse IPv4 publique du serveur dans l'enregistrement SPF du domaine expéditeur, et fournissent un enregistrement SPF pour un nom HELO SMTP distinct.
- Le webmail ferme le compositeur après l'envoi, conserve le brouillon si l'envoi échoue, et ouvre les dossiers Envoyés et les autres dossiers à leurs propres adresses.

### Ajouts

- Le webmail dispose d'une page de connexion, d'une boîte de réception et d'un compositeur rafraîchis.
- Choisir le vietnamien, l'anglais ou le chinois simplifié depuis l'écran de connexion du webmail ou depuis la boîte aux lettres.
- Le pied de page de connexion du webmail affiche le copyright de Mini Panel.

## [1.3.1] - 2026-12-06

### Ajouts

- Un onglet Déploiement pour les sites statiques en HTTPS sur Debian et Ubuntu. Envoyer un ZIP vérifié depuis la CI avec un jeton propre à chaque site, basculer les builds en production de façon atomique, et revenir au build précédent.
- Un onglet PM2 pour découvrir et gérer les processus Node.js existants appartenant au compte du site web.
- Correction de l'activation du webmail par site sur les sites hybrides Apache : seul Nginx est rechargé.
- La création de boîte aux lettres propose un mot de passe fort. Importer jusqu'à 50 boîtes à la fois depuis un CSV, un Excel XLSX ou des listes d'adresses en texte brut.
- Correction de la disposition mobile de la création de boîte aux lettres, et suppression de l'unité MB dupliquée dans l'étiquette du quota.
- Le déploiement statique prend aussi en charge EL9 et EL10. L'envoi, la distribution HTTPS, le retour arrière et le redémarrage du service ont été vérifiés sur AlmaLinux 9 et 10 avec SELinux en mode Enforcing.

## [1.3.0] - 2026-12-06

### Corrections

- Correction du code 403 renvoyé par Let's Encrypt HTTP-01 lorsque le processus worker de Nginx ne pouvait pas traverser le dossier d'état du panneau. Cela concerne les sites hybrides Nginx et Apache, et répare les installations concernées lors de la prochaine demande ou du prochain renouvellement de certificat.

## [1.2.9] - 2026-12-06

### Ajouts

- **Historique de supervision du serveur sur 30 jours.** Les graphiques de supervision proposent désormais 1 heure, 6 heures, 24 heures, 7 jours et 30 jours. Les mesures sont relevées toutes les 30 secondes ; les dernières 24 heures sont conservées en détail complet, tandis que l'historique plus ancien est stocké en moyennes de 5 minutes pour limiter l'occupation du disque.

### Modifications

- **Page d'accueil en chinois.** La page d'accueil refaite prend désormais en charge le chinois simplifié, y compris la détection de la langue du navigateur et le sélecteur de langue.

- **Nouvelle page d'accueil.** Chaque nouveau site web reçoit une page d'accueil refaite en vietnamien et en anglais, qui indique le fichier qui la sert, la version du runtime et les étapes suivantes pour ce type de site.
- **Les sites Node.js et Python reçoivent leur page d'accueil sous forme de vrai code.** Le fichier de démarrage est désormais un serveur `.js`/`.cjs`/`.mjs` (module ES pour `.mjs`) ou `.py` lisible, qui contient la page, au lieu d'une page HTML compactée sur une seule ligne. Cela corrige aussi le `{{FILE}}` littéral qui apparaissait sur l'ancienne page Node.js.

### Corrections

- **Installation sur Ubuntu 26.04 avec d'anciens processeurs.** nginx.org compile son nginx pour Ubuntu 26.04 pour x86-64-v3 ; sur un VPS dont le processeur ne dispose pas d'AVX2, l'installation s'arrêtait avec `nginx: CPU ISA level is lower than required`. Sur un tel processeur, l'installateur utilise désormais la version Ubuntu 24.04 du même nginx 1.30.7, qui fonctionne sur tout processeur x86-64 et charge les mêmes modules PageSpeed et ModSecurity.

## [1.2.8] - 2026-12-06

### Ajouts

- **Hybride Apache pour les sites PHP.** Choisissez le serveur web PHP dans les paramètres de chaque site. Apache prend en charge un jeu restreint de règles `.htaccess` et s'exécute pour chaque site avec son propre socket PHP-FPM et son propre espace de noms réseau privé. Nginx gère toujours les requêtes publiques, le TLS et l'ACME. L'hybride Apache prend en charge Debian/Ubuntu et EL9/EL10, avec SELinux en mode Enforcing vérifié sur AlmaLinux 9 et 10.
- **État d'Apache dans Services.** Consultez l'état du backend et du socket frontal de chaque site Apache, et ouvrez ses paramètres depuis la liste.

### Corrections

- L'aperçu du site web vérifie le bon socket PHP-FPM pour Apache et affiche l'état du service Apache et du socket frontal.
- Les changements de backend utilisent des sockets PHP-FPM distincts pour garder les bonnes permissions lors du passage d'Apache à nginx et inversement. Les sauvegardes indiquent lorsque le site exige Apache.

## [1.2.7] - 2026-12-05

### Ajouts

- **Analyse de logiciels malveillants (YARA).** Une nouvelle section de la page Sécurité recherche, dans les fichiers PHP et JavaScript de chaque site web, les formes typiques des webshells et des portes dérobées (eval de charges utiles décodées, commandes reçues de la requête, webshells connus, shells et mineurs en Node.js). Elle installe `yara` lorsqu'on l'active, analyse chaque nuit avec la priorité la plus basse (un quart d'un cœur, disque en veille), ignore `node_modules`, `vendor` et les fichiers de plus de 2 Mo, et ne relit que les fichiers nouveaux ou modifiés. Elle signale seulement : rien n'est supprimé ni modifié, et une découverte peut être mise de côté. `mpn scan status|enable|disable|run|ignore` fait la même chose en SSH.
- **PostgreSQL.** La page Services installe PostgreSQL depuis les dépôts PGDG, dans la version majeure de votre choix, à côté de MariaDB ou MySQL. Une nouvelle base indique sur quel serveur elle se trouve ; cela ne peut pas être modifié plus tard. Le serveur n'écoute que sur les adresses de loopback et accepte les mots de passe SCRAM. Les sauvegardes exportent et restaurent les bases PostgreSQL avec `pg_dump` et `psql`.
- **Adminer pour PostgreSQL.** Le bouton Adminer de l'onglet Bases de données d'un site web ouvre Adminer 6.3.2 connecté avec un rôle temporaire pour cette seule base, qui expire après 30 minutes ou à la déconnexion. Le formulaire de connexion propre à Adminer est désactivé. Il utilise le thème de Mini Panel, également utilisé pour phpMyAdmin (qui a lui aussi un commutateur clair/sombre), avec le logo de Mini Panel et un commutateur clair/sombre.
- **phpMyAdmin dans le thème Harbor.** phpMyAdmin a un nouvel aspect conçu pour le panneau (Harbor : bleu et encre avec un accent orange, un arbre latéral sombre, tableaux et formulaires à plat, icônes Lucide, typographie Geist servie par le panneau lui-même), avec un commutateur clair/sombre en haut à droite, qui mémorise le choix dans le navigateur. phpMyAdmin n'a pas de bouton de suppression : il suit le serveur de bases de données. `mpn panel migrate` réécrit aussi le thème lorsque le panneau est déjà à jour. `mpn panel migrate` l'installe sur les serveurs existants.
- **Redis et Memcached par site web.** La page Services installe les programmes ; chaque site active son propre serveur dans son onglet Aperçu, exécuté sous le compte du site sur un socket que seul ce site peut ouvrir, avec la mémoire que vous choisissez (16 à 2048 Mo). Cette mémoire compte dans la part allouée aux services d'arrière-plan.
- **Désinstallation.** Les paramètres et `mpn uninstall -mode backup|all` suppriment le panneau et tout ce qu'il a installé. En mode sauvegarde, chaque site est d'abord sauvegardé dans `/root/mpn-backups-<time>`, et une sauvegarde échouée interrompt la désinstallation avant toute suppression.

### Modifications

- PHP 7.3 et versions antérieures peuvent être installés sur une machine avec MySQL 8. L'installation active l'ancien plugin de mot de passe de MySQL (dans `99-mpn_legacy.cnf`) et redémarre MySQL ; si MySQL ne démarre pas avec cette configuration, le fichier est retiré et MySQL redémarré. Les utilisateurs de bases créés auparavant conservent la connexion plus forte : redéfinissez leur mot de passe dans l'onglet Bases de données (ou avec `mpn db passwd`), ce qui les fait passer à l'ancien plugin. La page Services le signale au-dessus des versions de PHP.
- À partir de la taille tablette, le menu principal passe sur une deuxième ligne au lieu de masquer les liens au-delà du bord droit.
- À partir de la taille tablette, le pied de page reste en bas de l'écran pendant le défilement de la page, comme l'en-tête reste en haut. L'avis de nouvelle version s'affiche au-dessus.

## [1.2.6] - 2026-12-01

### Ajouts

- **Se connecter au stockage depuis le navigateur.** Dropbox, OneDrive, Box, pCloud, Google Drive (jeton rclone) et les autres stockages qui se connectent via le navigateur n'ont plus besoin de `rclone authorize` sur votre propre ordinateur. L'onglet Sauvegardes affiche un lien de connexion ; une fois l'accès autorisé, collez l'adresse (ou le code) fourni par le stockage, et le panneau se connecte et le teste. « Utiliser ma propre application » accepte votre propre identifiant et secret client, ce qui vaut mieux que l'application partagée par tous les utilisateurs de rclone. Un jeton produit par `rclone authorize` peut toujours être collé. Une connexion restée à moitié faite peut être annulée et expire d'elle-même.
- **Sauvegardes conservées sur ce serveur.** Avec la copie hors site activée, l'onglet Sauvegardes affiche un second nombre, *Conservées sur ce serveur*, compris entre 0 et le nombre conservé dans le stockage. Les sauvegardes au-delà sont supprimées du serveur une fois la copie de chacune dans le stockage vérifiée intégralement ; une sauvegarde qui ne peut pas être vérifiée reste. Enregistrer le nombre lance aussitôt une copie, si bien que les plus anciennes sauvegardes disparaissent en quelques minutes et non à la prochaine nuit. `mpn backup local -site NAME -n 2 -apply` fait la même chose en SSH.
- **Part de mémoire pour les services d'arrière-plan.** L'ensemble des services d'arrière-plan de tous les sites web peut utiliser au plus 40 % de la mémoire du serveur (`mpn bg limit -percent 10..90` modifie cette valeur), afin que la base de données et les sites web gardent le reste. Un service sans limite propre reçoit un quart de cette part, et l'onglet Arrière-plan l'indique comme « (par défaut) ».

### Modifications

- L'installateur à l'adresse `mpanel.biz/install.sh` ne fait confiance à `SHA256SUMS` qu'après vérification de sa signature minisign avec la clé de publication, avec `openssl` et sans rien télécharger. Une signature absente ou fausse interrompt l'installation et rien n'est installé ; il n'y a aucun repli sur la seule somme de contrôle.
- L'onglet Sauvegardes affiche les deux nombres sous forme de lignes, avec le champ et le bouton Enregistrer à droite.

### Notes de mise à niveau

- Les services d'arrière-plan existants conservent leurs fichiers d'unité jusqu'à leur réécriture. Exécutez une fois `mpn bg sync -all` après la mise à jour (ou modifiez un service dans l'onglet Arrière-plan) pour que ceux sans limite reçoivent la valeur par défaut de la part ci-dessus.

## [1.2.5] - 2026-11-27

### Ajouts

- **Utilisateurs de site.** L'administrateur peut créer des comptes qui n'accèdent qu'à des sites web choisis, chacun avec un rôle : *view* voit les pages, fichiers, sauvegardes et activités d'un site ; *manage* modifie aussi les fichiers, bases de données, tâches cron, services d'arrière-plan, WordPress et e-mails ; *full* modifie aussi le SSL, le vhost, SSH et le terminal, et restaure les sauvegardes. Users et access (`/users`) permettent de les créer, de définir leurs sites et rôles, de réinitialiser un mot de passe, de désactiver, supprimer ou désactiver la 2FA. Les pages et boutons inaccessibles à un utilisateur sont masqués, et le panneau refuse la requête de toute façon. Un utilisateur de site dispose de sa propre 2FA et change son propre mot de passe dans les Paramètres ; les réglages du serveur restent à l'administrateur. phpMyAdmin n'est ouvert à un utilisateur de site que si l'administrateur l'autorise et que l'utilisateur peut gérer le site propriétaire de la base ; une fenêtre phpMyAdmin déjà ouverte continue de fonctionner jusqu'à l'expiration de son utilisateur de base temporaire, 30 minutes après son ouverture. L'activité n'affiche à un utilisateur de site que les événements de ses sites. `mpn web user-off NAME` en désactive un en SSH.
- **Services d'arrière-plan.** Un site PHP, Node.js ou Python peut exécuter jusqu'à 10 commandes de longue durée, comme un worker de file d'attente ou un bot, sous forme de services systemd sous le compte du site (onglet Arrière-plan, ou `mpn bg`). Chacun peut être activé, désactivé, redémarré et doté d'une limite de mémoire, et l'onglet indique s'il tourne. Ils sont réécrits lorsque la version PHP, Node.js ou Python du site change, et supprimés avec le site. `mpn bg sync -site NAME` (ou `-all`) réécrit tous les services depuis la base et supprime les restes.
- **Menu de secours.** `sudo mpn` dans un terminal affiche les commandes pour retrouver l'accès : réinitialiser le mot de passe administrateur, désactiver la 2FA, désactiver un utilisateur de site, créer un nouveau lien de configuration, désactiver le certificat du panneau, afficher ou annuler un changement de port, débloquer une adresse, désactiver le pare-feu et redémarrer le panneau. Chacune demande confirmation avant de modifier quoi que ce soit et affiche la commande qu'elle exécute. Dans un script ou un pipe, `mpn` affiche son usage comme avant.

## [1.2.4] - 2026-11-25

### Ajouts

- **Avis de mise à jour.** Le panneau recherche seul une nouvelle version, 30 secondes après son démarrage puis toutes les 6 heures, et conserve ce qu'il a trouvé d'un redémarrage à l'autre. Lorsqu'une version existe, la page Mise à jour affiche le journal de chaque version postérieure à celle en cours, dans la langue du panneau, avec un bouton qui l'installe ; chaque autre page affiche un avis dans l'angle inférieur droit qui mène à cette page. Une fois le programme exécuté sur la version, l'avis disparaît. Le × de l'avis le masque dans ce navigateur jusqu'à la prochaine version. « Vérifier maintenant » interroge GitHub immédiatement.
- **PHP 5.6**, pour les anciens sites qui ne peuvent pas encore migrer. Sur Debian et Ubuntu, il vient de Sury (`php5.6-*`, que Sury corrige encore) ; sur AlmaLinux, Rocky Linux et CentOS Stream 9 et 10, il vient de [mpn-packages](https://github.com/marixdev/mpn-packages/releases/tag/el-r3), compilé avec OpenSSL 1.0.2u lié en interne. Il dispose de mysqli, PDO et des anciennes fonctions `mysql_*`, d'opcache, gd, curl, mbstring, xml et zip. PHP n'a publié aucune correction de sécurité pour la 5.6 depuis janvier 2019 : ne l'utilisez que pour un site qui ne peut pas fonctionner en 7.4 ou plus récent.
- **Accès distant aux bases de données.** Une base peut être jointe depuis des adresses choisies sur le port 3306 (Bases de données › Accès distant). Le serveur n'écoute sur toutes les adresses que lorsqu'une base en autorise au moins une ; le pare-feu n'ouvre le 3306 que pour ces adresses, et l'utilisateur créé pour elles n'a des droits que sur cette base. Changer le mot de passe le change pour toutes les adresses. `mpn db remote` fait la même chose en SSH.
- **Paramètres du serveur de bases de données.** Services › Base de données › Paramètres modifie `max_connections`, le pool de tampons, la taille des paquets, les délais d'expiration et quelques autres valeurs, chacune dans une plage vérifiée. Le serveur est redémarré avec le nouveau fichier ; s'il ne démarre pas, l'ancien fichier est remis en place et le serveur redémarré avec lui.
- **SSL via le DNS Cloudflare.** Un site derrière le proxy Cloudflare (nuage orange), ou un nom qui ne pointe pas encore ici, peut obtenir son certificat avec un enregistrement TXT : indiquez un jeton API avec Zone:Read et DNS:Edit dans l'onglet SSL. Le jeton est conservé pour les renouvellements, lisible par root seulement.
- **Se souvenir de ce navigateur.** La page de connexion peut garder un navigateur connecté pendant 30 jours. Les connexions survivent désormais à un redémarrage ou à une mise à jour du panneau. Les Paramètres indiquent combien de navigateurs sont connectés et déconnectent tous les autres ; un nouveau mot de passe déconnecte tous les navigateurs, `mpn web passwd` compris.
- **Nombre de sauvegardes conservées.** L'onglet Sauvegardes d'un site fixe combien de sauvegardes sont conservées, de 1 à 365 (7 jusqu'à modification). La sauvegarde nocturne, une sauvegarde faite à la main et la copie vers le stockage conservent ce nombre ; une valeur plus petite supprime aussitôt les plus anciennes sauvegardes du site. `mpn backup keep -site NAME -n 3 -apply` fait la même chose en SSH.

### Corrections

- L'installation s'arrêtait à l'étape du swap avec « fallocate failed: Text file busy » sur les machines dont l'hébergeur a créé un `/swapfile` et l'utilise déjà. Le swap existant est désormais conservé, et ce qui manque va dans un fichier séparé, `/swapfile-mpn`. Sur un système de fichiers sans fallocate, le fichier est écrit avec dd.
- Le renouvellement d'un certificat échouait pour un site derrière Cloudflare en mode « Full » avec « Always use HTTPS » : l'autorité suivait la redirection vers https, où le site envoyait tous les chemins, défi compris, ailleurs. Le serveur https répond désormais lui-même à `/.well-known/acme-challenge/`, et la vérification avant une demande suit les redirections sur le même nom, comme le fait Let's Encrypt.
- L'installateur phpBB échouait à la fin avec « The ../styles/prosilver/template directory does not exist » : le panneau supprimait `/install/` dès qu'un administrateur existait, alors que l'installateur tournait encore depuis ce dossier. Il attend désormais la fin de l'installateur.
- Dans l'éditeur de fichiers, Ctrl+A en dehors du texte et la copie depuis un menu ne prenaient que les lignes affichées à l'écran. Elles prennent désormais tout le fichier.

### Notes de mise à niveau

- La première recherche de version est faite 30 secondes après le démarrage du panneau ; jusque-là, la page Mise à jour indique qu'elle n'a pas encore cherché.

## [1.2.3] - 2026-11-22

### Ajouts

- **Journal d'activité.** Une nouvelle page Activité enregistre ce qui a été fait via le panneau : connexions, sites web, fichiers, bases de données, SSL, sauvegardes, pare-feu et sécurité, avec l'heure, l'adresse, le site web et le succès ou l'échec. Chaque site web a son propre onglet Activité. Filtres par site, type, adresse et dates ; export CSV de jusqu'à 1000 lignes. Les entrées sont conservées 90 jours et ne sont écrites que par l'assistant root, si bien qu'elles ne peuvent pas être modifiées ni supprimées depuis le panneau. Les mots de passe, clés, certificats, contenus de fichiers et ce qui est saisi dans le terminal ne sont jamais enregistrés. Voir [Journal d'activité](https://mpanel.biz/activity/).
- **Alertes Telegram.** La nouvelle page Telegram envoie un message lorsqu'un service s'arrête, qu'un site web ne répond plus, que le CPU, la mémoire ou le disque reste au-dessus d'un seuil, qu'une personne se connecte depuis une nouvelle adresse, que fail2ban bannit une adresse, qu'une sauvegarde échoue, qu'un certificat est sur le point d'expirer, ou qu'un changement marqué Important est enregistré dans le journal d'activité. Un panneau sert de centre et héberge le bot ; les autres serveurs s'y associent par un code à usage unique et envoient un rapport chaque minute, et un serveur muet pendant 3 minutes est signalé. Les alertes tournent dans leur propre service, `mpn-notify`, et continuent pendant que le panneau redémarre ou se met à jour. Voir [Alertes Telegram](https://mpanel.biz/notify/).
- **Ports des services.** Une nouvelle carte de la page Pare-feu déplace SSH, le panneau, phpMyAdmin ou le webmail vers un autre port. SSH et le panneau changent en deux étapes : le nouveau port s'ouvre à côté de l'ancien, et l'ancien ne se ferme qu'après votre confirmation que le nouveau fonctionne ; sans confirmation, seul l'ancien port est rétabli au bout de 10 minutes. Les règles du pare-feu et les jails fail2ban suivent le changement. `mpn port status|set|finish|cancel` fait la même chose en SSH. Voir [Pare-feu › Ports des services](https://mpanel.biz/firewall/#service-ports).
- **phpBB.** phpBB 3.3.19 peut être choisi comme code d'un nouveau site web PHP. Le panneau télécharge le paquet officiel, vérifie son SHA-256, crée la base de données et écrit une configuration nginx conçue pour phpBB (routes `app.php`, PATH_INFO, dossiers internes refusés). Vous terminez dans l'installateur de phpBB lui-même, à `/install/`, avec les informations de base affichées sur la page de résultat. Dès qu'un administrateur existe, le panneau ferme `/install/` et supprime le dossier dans la minute qui suit.

### Corrections

- Le terminal et le gestionnaire de fichiers de chaque site web échouaient sur un serveur dont SSH écoute sur un port autre que le 22, comme certains hébergeurs le configurent. Le panneau se connectait toujours à `127.0.0.1:22`. Il demande désormais à l'assistant root le port sur lequel sshd écoute, garde la réponse une minute, et la redemande lorsqu'une connexion est refusée, si bien qu'un port changé plus tard est trouvé sans redémarrage.
- Sur Ubuntu 24.04 et plus récent, où sshd n'est démarré par `ssh.socket` qu'à l'arrivée d'une connexion, le pare-feu ne pouvait pas lire le port SSH et gardait le 22 ouvert au lieu du vrai port, ce qui coupait l'accès SSH sur un serveur dont SSH n'est pas sur le 22. Le panneau lit désormais aussi le port depuis `ssh.socket`, et seulement pendant son exécution : systemd affiche aussi les adresses d'un socket désactivé, si bien que sur Debian l'ancien port (22) restait listé et ouvert à côté du nouveau après un changement.
- Sur AlmaLinux, Rocky Linux et CentOS Stream, l'étape SELinux étiquetait le port 2612 pour le webmail quel que soit le port du panneau. Avec un port de panneau autre que 2610, nginx ne pouvait pas écouter sur le port du webmail. L'étiquette suit désormais le port du panneau, et activer le webmail réétiquette son port.

### Modifications

- Ubuntu 26.04 prend désormais nginx 1.30.7 depuis nginx.org, comme tous les autres systèmes pris en charge, avec les modules PageSpeed et ModSecurity de [mpn-packages](https://github.com/marixdev/mpn-packages/releases/tag/nginx-1.30.7-r2). Il conservait auparavant le nginx 1.28.3 d'Ubuntu, que le panneau verrouille avec `apt-mark hold` ; un paquet verrouillé ne reçoit aucune mise à jour de sécurité, si bien qu'une machine installée avant le 18 novembre restait sans le correctif de CVE-2026-123007.

### Notes de mise à niveau

- Sur Ubuntu 26.04, `mpn update` remplace le `nginx` d'Ubuntu, `nginx-module-pagespeed` (We-Amp) et `libnginx-mod-http-modsecurity` par nginx 1.30.7 de nginx.org et les modules compilés pour lui, en un seul passage apt. Les sites et réglages du panneau dans `/etc/nginx` sont conservés. Si le nouveau nginx échoue à `nginx -t`, les anciens paquets et fichiers apt sont remis en place et la mise à jour s'arrête ; les fichiers d'avant la modification se trouvent dans `/var/backups/mpn-nginx-upgrade/old`.

## [1.2.2] - 2026-11-19

### Sécurité

- nginx passe de 1.28.3 à 1.30.7, ce qui corrige les avis de sécurité nginx du 18 novembre 2026, dont CVE-2026-123007 (corruption de mémoire dans le contrôle de flux HTTP/2, accessible sans être connecté sur tout site utilisant HTTP/2) et CVE-2026-118899. La branche 1.28 ne reçoit aucun correctif. Les modules PageSpeed et ModSecurity sont recompilés pour 1.30.7 ([nginx-1.30.7-r1](https://github.com/marixdev/mpn-packages/releases/tag/nginx-1.30.7-r1), [el-r2](https://github.com/marixdev/mpn-packages/releases/tag/el-r2)) et vérifiés par SHA-256 comme auparavant.

### Corrections

- `mpn update` remettait la version précédente sur une machine où le compte administrateur n'avait pas encore été créé, car `/login` redirige alors le navigateur vers `/setup`, et la vérification prenait cela pour un panneau qui ne répond pas. La correction fonctionne pour les mises à jour à partir de la 1.2.2.
- La police propre au panneau (JetBrains Mono) était refusée par la politique de sécurité du contenu sur chaque page.

### Notes de mise à niveau

- `mpn update` (et la page Mise à jour) fait passer nginx d'une machine installée par une version antérieure à 1.30.7, avec les modules qu'il charge. L'ancienne configuration et les anciens modules sont conservés dans `/var/backups/mpn-nginx-upgrade/old`. Si le nouveau nginx échoue à `nginx -t`, l'ancien paquet, les modules et le verrouillage sont remis en place et la mise à jour s'arrête. Ubuntu 26.04 conserve le nginx de la distribution.

## [1.2.1] - 2026-11-18

### Corrections

- Les pages du panneau étaient plus lentes en 1.2.0, parce que rclone faisait peser le programme `mpn` 109 Mo et que chaque démarrage prenait environ 100 ms de plus, alors que le panneau lance `mpn` plusieurs fois pour chaque page. rclone est désormais livré dans un second programme, `/usr/local/bin/mpn-cloud` (le même code source compilé avec rclone), que `mpn` n'exécute que pour connecter un stockage et pour copier, lister ou récupérer les sauvegardes. `mpn` fait de nouveau 19 Mo et démarre en 0,02 s au lieu de 0,18 s sur un serveur à 1 vCPU.
- La liste des stockages hors site affichait des clés de traduction comme `cld.kind.azureblob` pour les stockages issus de la liste de rclone. Chacun affiche désormais son nom, une description et une indication, et une zone de recherche filtre la liste.

### Modifications

- La mise à jour dispose de sa propre page, **Mise à jour** dans le menu principal, au lieu d'une section des Paramètres.
- Le panneau et le site de documentation sont en anglais par défaut. Un navigateur qui demande le vietnamien ou le chinois l'obtient, et le menu des langues permet toujours de changer. Les anciennes adresses de documentation sous `/en/` renvoient vers les nouvelles.

### Notes de mise à niveau

- `mpn update`, le bouton Mise à jour du panneau et l'installateur téléchargent les deux programmes. Une machine mise à jour depuis la 1.2.0, qui ne connaissait que `mpn`, reçoit `mpn-cloud` lorsque le nouveau `mpn` exécute `mpn panel migrate -apply` à la fin de la mise à jour.
## [1.2.0] - 2026-11-18

### Ajouts

- Mettre à jour le panneau depuis l'interface (Paramètres, Mises à jour) ou avec `mpn update -apply`. Le `SHA256SUMS` de chaque version est signé avec minisign, et le panneau n'accepte qu'une version dont la signature correspond à la clé intégrée au programme. Le commentaire signé indique la version, si bien qu'une ancienne version ne peut pas être présentée comme une nouvelle. Le programme en cours d'exécution est conservé sous `/usr/local/bin/mpn.prev` et remis en place si le panneau ne répond pas après la mise à jour.
- Les copies de sauvegarde hors site passent désormais par rclone : Google Drive, S3 (Cloudflare R2, AWS, Wasabi…), Backblaze B2, SFTP, WebDAV (Nextcloud, ownCloud) et FTP/FTPS. Une connexion n'est enregistrée qu'après que le panneau a écrit, relu puis supprimé un fichier de test. Le formulaire ne transmet à rclone que les champs d'une liste fixe, si bien qu'aucune option ne peut exécuter une commande ou lire un fichier de la machine.
- Une option pour voir les adresses réelles des visiteurs lorsque les sites sont derrière Cloudflare (Sécurité, ou `mpn security cloudflare -on -apply`). nginx prend l'adresse depuis `CF-Connecting-IP`, mais seulement pour les connexions venant des réseaux publiés par Cloudflare. Désactivée par défaut.
- L'installation de MariaDB ou MySQL installe aussi phpMyAdmin, si bien que l'onglet Bases de données peut l'ouvrir immédiatement.
- `mpn panel migrate` amène une machine installée par une version plus ancienne à la configuration qu'écrit une installation neuve. L'installateur et `mpn update` l'exécutent.

### Modifications

- Le panneau écoute sur le socket Unix `/run/mpn-web/web.sock`, que systemd crée et conserve (`mpn-web.socket`), au lieu de `127.0.0.1:8780`. Seuls nginx et phpMyAdmin (groupe `mpn-front`) peuvent s'y connecter. Le socket reste en place pendant le redémarrage du panneau, si bien qu'aucun autre programme ne peut le remplacer. L'adresse du client dans `X-Real-IP` n'est approuvée que lorsque le panneau écoute sur ce socket.
- Les nouveaux sites Node.js et Python (Debian, Ubuntu) écoutent sur le socket Unix `/run/mpn-app/<site>/app.sock` et n'ouvrent aucun port TCP. Seul nginx peut s'y connecter. Le chemin du socket figure dans `SOCKET`, et `PORT` contient le même chemin, car `listen(process.env.PORT)` de Node.js accepte un chemin. Un champ de port vide signifie le socket ; un numéro de port fait écouter l'application sur `127.0.0.1` comme auparavant. Les sites existants conservent leur port. Sur la famille RHEL, les applications utilisent toujours un port.
- La page de configuration `/setup` ne s'ouvre qu'avec un lien portant une clé à usage unique. L'installateur l'affiche, le message de connexion SSH le montre jusqu'à la création du compte, et `mpn web setup-link` le réaffiche. Auparavant, quiconque ouvrait `/setup` en premier créait le compte.
- Node.js n'est installé que si `SHASUMS256.txt` porte une signature valide d'un responsable des publications Node.js. Elle est vérifiée avec `gpgv` à l'aide de 29 clés intégrées à mpn, si bien que ni nodejs.org ni un miroir ne peuvent choisir les clés. `gpgv` fait partie des paquets de base.
- Le MANIFEST d'une sauvegarde contient le SHA-256 de chaque fichier et un HMAC calculé avec la clé propre à la machine (`/etc/mpn/backup.key`, mode 0600). Une sauvegarde téléchargée depuis un stockage hors site doit être signée par cette machine, et chaque fichier doit correspondre à sa somme.
- Un vHost écrit à la main ne peut pas journaliser en dehors de `/var/log/mpn/sites/<site>/`, et les directives qui lisent des fichiers ou affectent toute la machine (`include`, `load_module`, `ssl_certificate` hors des dossiers de certificats du site, `*_temp_path`, `*_cache_path`, `user`, `pid`…) sont refusées. nginx ouvre les fichiers journaux en root avant de passer au compte des workers.
- Laravel reçoit `DB_HOST=localhost` (via le socket Unix), comme WordPress et CodeIgniter le recevaient déjà.
- Le QR code de la 2FA est dessiné par le code propre au panneau, en remplacement de la bibliothèque go-qrcode, qui n'est plus maintenue.
- Les commandes et opérations exécutées en root créent les dossiers dans le répertoire personnel d'un site par des descripteurs de dossier ouverts, et ne suivent jamais les liens symboliques, si bien que le compte du site ne peut pas utiliser un lien symbolique pour faire pointer root vers un autre fichier.
- Une base de données ne peut pas être créée avec un nom qui appartient de plus près à un autre site (par exemple `blog_shop` lorsque le site `blog-shop` existe).
- Lorsque trop de connexions attendent pour hacher un mot de passe, le panneau répond 429 immédiatement au lieu de faire la file, si bien qu'une rafale de tentatives de devinage de mot de passe ne peut pas monopoliser tout le CPU.
- Le code source public inclut les tests, et GitHub Actions exécute gofmt, vet, les tests et govulncheck à chaque push.

### Notes de mise à niveau

- Les sauvegardes créées avec la 1.1.x ne sont pas signées ; elles ne peuvent donc plus être téléchargées depuis un stockage hors site. Les sauvegardes stockées sur la machine se restaurent comme avant.
- Un site dont le vHost écrit à la main utilise `include` ou journalise ailleurs signale une erreur à sa prochaine application, tant que ce point n'est pas corrigé.

## [1.1.1] - 2026-11-14

### Corrections

- Les sauvegardes archivent désormais tout le dossier `htdocs` lorsque la racine web se trouve en dessous, par exemple `htdocs/public` pour Laravel, Flarum ou Symfony. Auparavant, une sauvegarde ne contenait que `public/` et n'avait ni `config.php`/`.env`, ni `storage` (fichiers envoyés), ni `vendor`, si bien que le site ne pouvait pas redémarrer après une restauration. Les sites dont la racine web est `htdocs` elle-même ne changent pas.
- Le MANIFEST de ces sauvegardes contient une nouvelle ligne, `files_root=htdocs`, sur laquelle la restauration s'appuie : les anciennes sauvegardes (qui ne contiennent que la racine web) sont toujours extraites dans la racine web comme avant. mpn 1.1.0 et les versions antérieures ne peuvent pas lire le nouveau MANIFEST, donc mettez à jour avant de restaurer de nouvelles sauvegardes.

## [1.1.0] - 2026-11-13

### Ajouts

- Fonctionne sur AlmaLinux, Rocky Linux et CentOS Stream 9 et 10, en x86_64 comme en arm64. Nginx 1.28.3 vient de nginx.org et est verrouillé avec `dnf versionlock` ; PHP 7.4 et plus récent depuis Remi (avec EPEL) ; PHP 7.0 à 7.3, le module ModSecurity et OWASP CRS 4.25.2 depuis la version [el-r1](https://github.com/marixdev/mpn-packages/releases/tag/el-r1) de mpn-packages ; PageSpeed depuis la version [nginx-1.28.3-r3](https://github.com/marixdev/mpn-packages/releases/tag/nginx-1.28.3-r3). Chaque téléchargement est vérifié par un SHA-256 épinglé.
- MariaDB vient de rpm.mariadb.org et MySQL de repo.mysql.com ; les clés de signature des deux dépôts sont vérifiées par empreinte. EL10 ne propose que MySQL 8.4.
- SELinux reste activé : le panneau étiquette les dossiers des sites, les journaux, les sockets PHP-FPM, les venvs des sites Python, Node.js, les boîtes aux lettres et le port du panneau, et active `httpd_can_network_connect` pour que les sites puissent joindre leurs bases de données et des services externes.
- L'installateur désactive firewalld, car le panneau gère le pare-feu avec nftables.
- Courrier sur la famille RHEL : les mots de passe des boîtes sont hachés en bcrypt (`BLF-CRYPT`), car Dovecot n'y dispose pas d'argon2 ; OpenDKIM écoute sur le port 8891 en loopback, car la politique SELinux n'autorise pas Postfix à se connecter à son socket.

### Modifications

- Les modules nginx se trouvent désormais dans le dépôt mpn-packages (anciennement mpn-nginx-modules ; l'ancienne adresse redirige toujours vers lui).

## [1.0.3] - 2026-11-13

### Ajouts

- Fonctionne sur les machines ARM (arm64, aarch64). L'installateur reconnaît aarch64 et télécharge `mpn_linux_arm64`. Les modules PageSpeed et ModSecurity pour arm64 viennent de la version [nginx-1.28.3-r2](https://github.com/marixdev/mpn-packages/releases/tag/nginx-1.28.3-r2) (compilés sur les runners ARM de GitHub, SHA-256 épinglé par système d'exploitation et architecture). Le webmail passe à [mpn-mail 1.0.2](https://github.com/marixdev/mpn-mail/releases/tag/v1.0.2), qui fournit un build `mpn-mail_linux_arm64`.
- Activer le courrier supprime les serveurs de messagerie existants qui occupent le port 25 (Exim, Sendmail, OpenSMTPD) avant d'installer Postfix, au lieu de s'arrêter et de demander de les retirer à la main.

### Corrections

- Le courrier peut être activé sur Debian 13 (et Ubuntu 26.04) : le panneau reconnaît Dovecot 2.4 et écrit `dovecot.conf` dans la nouvelle syntaxe (`dovecot_config_version`, `mail_driver`, le quota `quota_storage_size`). Dovecot 2.3 conserve l'ancienne configuration.
- L'étape d'installation des paquets de base installe et active `cron` : certaines images Debian 13 ne l'ont pas, si bien que l'onglet Cron ne pouvait exécuter aucune tâche.

## [1.0.2] - 2026-11-12

### Ajouts

- Le gestionnaire de fichiers propose Couper, Copier et Coller, dans le menu du clic droit, dans la barre lorsque plusieurs éléments sont sélectionnés, et avec Ctrl+X, Ctrl+C, Ctrl+V. Les éléments coupés ou copiés sont mémorisés par site web dans l'onglet ouvert du navigateur, si bien que vous pouvez ouvrir un autre dossier et coller là. Un clic droit sur un dossier colle dans ce dossier.
- Copier dans le dossier qui contient l'original nomme la copie `name (copy).ext`, `name (copy 2).ext`, etc. Les copies gardent les permissions de l'original ; les liens et fichiers spéciaux sont ignorés.

### Sécurité

- Le collage n'écrase jamais rien : si un nom existe déjà dans le dossier cible, rien n'est déplacé ni copié. Un dossier ne peut pas être collé dans lui-même ni dans un de ses sous-dossiers, et rien ne peut sortir du répertoire personnel du site web.

## [1.0.1] - 2026-11-12

### Ajouts

- Interface en chinois simplifié (`zh`), à côté du vietnamien et de l'anglais. Choisissez-la avec le bouton de langue de la barre supérieure, également sur la page de connexion et `/setup` ; à la première visite, le panneau choisit d'après `Accept-Language` du navigateur.
- La pile de polices ajoute PingFang SC, Microsoft YaHei et Noto Sans CJK SC, car JetBrains Mono ne contient pas de caractères chinois.

### Modifications

- Le webmail passe à [mpn-mail 1.0.1](https://github.com/marixdev/mpn-mail/releases/tag/v1.0.1), qui inclut le chinois et suit la langue du panneau.
- Les descriptions des réglages PHP de l'onglet Aperçu suivent désormais la langue choisie ; auparavant, elles étaient toujours en vietnamien.
- Le README est désormais aussi disponible en anglais et en chinois ([README.zh.md](README.zh.md)), avec un tableau des dépôts complémentaires (mpn-mail, mpn-nginx-modules).

## [1.0.0] - 2026-11-12

Première version : sites PHP, Node.js, Python, statiques et proxy ; SSL Let's Encrypt ; MariaDB/MySQL et phpMyAdmin ; e-mail et webmail mpn-mail 1.0.0 ; sauvegardes ; pare-feu, ModSecurity, fail2ban, 2FA ; supervision ; interface en vietnamien et en anglais.

[1.2.0]: https://github.com/marixdev/mini-panel/compare/v1.1.1...v1.2.0
[1.1.1]: https://github.com/marixdev/mini-panel/compare/v1.1.0...v1.1.1
[1.1.0]: https://github.com/marixdev/mini-panel/compare/v1.0.3...v1.1.0
[1.0.3]: https://github.com/marixdev/mini-panel/compare/v1.0.2...v1.0.3
[1.0.2]: https://github.com/marixdev/mini-panel/compare/v1.0.1...v1.0.2
[1.0.1]: https://github.com/marixdev/mini-panel/compare/v1.0.0...v1.0.1
[1.0.0]: https://github.com/marixdev/mini-panel/releases/tag/v1.0.0
