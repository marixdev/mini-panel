package web

func init() {
	for k, v := range map[string]string{
		"page.activation":         "Activar Mini Panel",
		"activation.description":  "Vincula este VPS con tu cuenta de Mini Panel Community.",
		"activation.active":       "Activado",
		"activation.servers":      "Mis servidores",
		"activation.instructions": "Copia el código, confírmalo en tu cuenta Community y comprueba la activación.",
		"activation.link":         "Abrir activación Community",
		"activation.poll":         "Comprobar activación",
		"activation.privacy":      "Solo se utilizan el sistema operativo y un identificador protegido de la IP del servidor. No se envían contraseñas locales ni datos de sitios web.",
		"activation.begin":        "Iniciar activación gratuita",
		"activation.unavailable":  "Activación temporalmente no disponible. Inténtalo de nuevo.",
		"activation.expired":      "El código de activación ha caducado. Vuelve a empezar.",
	} {
		es[k] = v
	}
}
