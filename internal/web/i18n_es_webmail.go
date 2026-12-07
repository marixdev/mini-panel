package web

// English text of the web mail card of a website.
func init() {
	for k, v := range map[string]string{
		"act.webmail":  "Cambiar el webmail del sitio web %s",
		"wm.title":     "Webmail en este dominio",
		"wm.sub":       "Lee y envía correo en la ruta /webmail/ de este sitio web. No necesita dominio ni certificado adicionales. También funciona en subdominios.",
		"wm.on":        "Activado",
		"wm.off":       "Desactivado",
		"wm.btn.on":    "Activar webmail",
		"wm.btn.off":   "Desactivar webmail",
		"wm.note":      "Inicia sesión con tu dirección de correo completa y la contraseña del buzón desde cualquier dominio. El webmail comparte el origen del sitio web: las vulnerabilidades del sitio web podrían exponer el correo a un atacante. Actívalo solo en sitios web de confianza.",
		"wm.needs.ssl": "Primero activa SSL para este sitio web; las contraseñas no deben introducirse en una conexión insegura.",
		"wm.custom":    "Este sitio web usa un vHost personalizado. Añade manualmente la configuración de /webmail/.",
		"wm.err.ssl":   "Primero activa SSL: el webmail requiere HTTPS.",
		"wm.err.off":   "Primero activa el servidor de correo y el webmail en la página Correo.",
		"wm.err.old":   "La versión instalada del webmail no admite /webmail/. Desactiva y vuelve a activar el webmail en la página Correo para actualizarlo.",
	} {
		es[k] = v
	}
}
