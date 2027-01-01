package web

func init() {
	for k, v := range map[string]string{
		"alpine.site.local":          "El HTTP del sitio solo es accesible desde este servidor (bucle local).",
		"alpine.ssh.local":           "SSH/SFTP solo es accesible desde este servidor. Para acceder a archivos de forma remota, use el gestor de archivos o la terminal del panel.",
		"alpine.backup.note":         "Las copias locales diarias están disponibles a partir de 512 MiB de RAM; los perfiles inferiores usan copias manuales. La restauración sobrescribe archivos y tablas archivados, pero conserva archivos nuevos no relacionados.",
		"alpine.ssl.local":           "Solo se admiten certificados personalizados. HTTPS solo es accesible desde este servidor; no se admite la emisión ni renovación automática.",
		"alpine.website.unsupported": "El tipo de sitio, versión de PHP o aplicación seleccionada no es compatible. Las aplicaciones PHP en Alpine requieren PHP 8.3–8.5 nativo.",
		"alpine.webmail.local":       "Webmail solo escucha en la interfaz local. Utilice un túnel SSH o desactívelo y vuelva a activarlo con acceso público.",
		"alpine.webmail.public":      "Permitir acceso remoto a Webmail (puerto HTTPS; debe estar permitido en el cortafuegos del servidor y proveedor)",
		"alpine.runtime.title":       "Entornos de ejecución",
	} {
		es[k] = v
	}
}
