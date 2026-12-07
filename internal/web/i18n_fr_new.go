package web

// English text of the "add a website" flow.
func init() {
	for k, v := range map[string]string{
		"page.sitenew":     "Ajouter un site web",
		"sites.new":        "Ajouter un site web",
		"new.title":        "Ajouter un site web",
		"new.sub":          "Choisissez le type de site web à créer.",
		"new.back":         "Retour",
		"new.create":       "Créer le site web",
		"new.desc.php":     "Un site web PHP tel que WordPress ou Laravel. Chaque site web dispose de son propre pool de processus PHP.",
		"new.desc.python":  "Une application Python (Flask, Django, FastAPI…) exécutée comme service dans son propre environnement virtuel, avec nginx qui lui transmet les requêtes.",
		"new.desc.node":    "Une application Node.js exécutée comme service dédié, avec nginx qui lui transmet les requêtes.",
		"new.desc.static":  "Servez des fichiers HTML, CSS et d'images existants.",
		"new.desc.proxy":   "Transmet toutes les requêtes à une autre adresse, par exemple une application sur un autre serveur.",
		"f.hosts.hint":     "Un seul domaine, par ex. example.com. Configurez www plus tard dans Aperçu et émettez un certificat dans l'onglet SSL.",
		"f.user":           "Compte du site web",
		"f.user.hint":      "Le compte SSH/SFTP principal de ce site web. Rempli à partir du domaine ; vous pouvez le modifier.",
		"f.password":       "Mot de passe du compte",
		"f.password.hint":  "Utilisé pour SSH/SFTP. Après la création, il n'apparaît qu'une seule fois sur la page de résultat : enregistrez-le.",
		"f.password.gen":   "Générer un nouveau mot de passe",
		"f.password.empty": "Laissez vide pour une génération automatique",
		"res.access":       "Connexion SSH/SFTP\n  serveur :     %s\n  utilisateur : %s\n  mot de passe : %s",
		"err.password":     "Mot de passe invalide : utilisez de 12 à 64 caractères sans espace, guillemet, barre oblique inverse ni accent grave.",
		"err.sitename":     "Impossible de déduire un nom de site web à partir du domaine. Vérifiez le domaine.",
		"err.kind":         "Type de site web invalide.",
		"err.nohosts":      "Saisissez au moins un domaine.",
		"err.userreserved": "Le nom de compte %q est réservé par le système. Choisissez-en un autre.",
		"err.userexists":   "Le compte %q existe déjà sur ce serveur. Choisissez-en un autre.",
		"err.userused":     "Le compte %q est déjà utilisé par le site web %q. Choisissez-en un autre.",
		"err.siteused":     "Un site web nommé %q existe déjà.",
		"err.phpmissing":   "PHP %q n'est pas installé. Installez-le avec : mpn plan -php <version> -apply",
		"err.nodemissing":  "Node.js %q n'est pas installé. Installez-le avec : mpn plan -node <version> -apply",
		"new.nophp":        "Aucune version de PHP installée. Installez-en une avec : mpn plan -php 8.4 -apply",
		"new.nonode":       "Aucune version de Node.js installée. Installez-en une avec : mpn plan -node 22 -apply",
		"err.exitstatus":   "La commande a échoué. Consultez le détail du résultat ci-dessous.",
	} {
		fr[k] = v
	}
}
