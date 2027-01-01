package web

func init() {
	for k, v := range map[string]string{
		"alpine.site.local":          "Le HTTP du site est accessible uniquement depuis ce serveur (boucle locale).",
		"alpine.ssh.local":           "SSH/SFTP est accessible uniquement depuis ce serveur. Pour accéder aux fichiers à distance, utilisez le gestionnaire de fichiers ou le terminal du panneau.",
		"alpine.backup.note":         "Les sauvegardes locales quotidiennes sont disponibles à partir de 512 Mio de RAM ; les profils inférieurs utilisent des sauvegardes manuelles. La restauration écrase les fichiers et tables archivés, mais conserve les nouveaux fichiers sans rapport.",
		"alpine.ssl.local":           "Seuls les certificats personnalisés sont disponibles. HTTPS est accessible uniquement depuis ce serveur ; l’émission et le renouvellement automatiques sont indisponibles.",
		"alpine.website.unsupported": "Le type de site, la version de PHP ou l’application sélectionnée n’est pas pris en charge. Les applications PHP sur Alpine nécessitent PHP 8.3–8.5 natif.",
		"alpine.webmail.local":       "Webmail écoute uniquement sur l’interface locale. Utilisez un tunnel SSH ou désactivez-le puis réactivez-le avec un accès public.",
		"alpine.webmail.public":      "Autoriser l’accès distant à Webmail (port HTTPS à autoriser dans les pare-feu du serveur et du fournisseur)",
		"alpine.runtime.title":       "Environnements d’exécution",
	} {
		fr[k] = v
	}
}
