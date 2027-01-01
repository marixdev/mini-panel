package web

func init() {
	for k, v := range map[string]string{
		"alpine.site.local":          "Website HTTP is accessible only from this server (loopback).",
		"alpine.ssh.local":           "SSH/SFTP is accessible only from this server. For remote file access, use File Manager or Terminal in the panel.",
		"alpine.backup.note":         "Daily local backups are available on profiles with at least 512 MiB of RAM; smaller profiles use manual backups. Restore overwrites archived files and tables but keeps unrelated newer files.",
		"alpine.ssl.local":           "Only custom certificates are available. HTTPS is accessible only from this server; automatic certificate issuance and renewal are unavailable.",
		"alpine.website.unsupported": "The selected website type, PHP version or application is not supported. On Alpine, PHP applications require native PHP 8.3–8.5.",
		"alpine.webmail.local":       "Webmail listens on loopback only. Use an SSH tunnel or turn it off and enable public access explicitly.",
		"alpine.webmail.public":      "Allow remote access to Webmail (HTTPS port; host/provider firewall must permit it)",
		"alpine.runtime.title":       "Application runtimes",
	} {
		en[k] = v
	}
}
