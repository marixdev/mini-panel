package web

// English text of the terminal.
func init() {
	for k, v := range map[string]string{
		"tab.terminal":              "Terminal",
		"term.hint":                 "Sesión iniciada como la cuenta del sitio web.",
		"term.connecting":           "Conectando…",
		"term.connected":            "Conectado",
		"term.closed":               "Sesión finalizada",
		"term.failed":               "Error de conexión",
		"term.off":                  "Primero active el acceso SSH/SFTP para este sitio web en la pestaña",
		"term.loginfail":            "No se puede iniciar sesión como la cuenta del sitio web. Revise la clave del panel en la pestaña SSH/SFTP.",
		"term.toomany":              "Hay demasiados terminales abiertos. Cierre algunos e inténtelo de nuevo.",
		"term.snippets":             "Comandos guardados",
		"term.snippets.add":         "Nuevo comando guardado",
		"term.snippets.insert":      "Insertar en la terminal",
		"term.snippets.invalid":     "Escribe un nombre y un comando de una línea sin caracteres de control.",
		"term.snippets.unavailable": "No se pudieron leer o guardar comandos en el servidor.",
		"site.insights.hint":        "Mide el sitio con Google Lighthouse.",
		"site.insights.open":        "Probar rendimiento",
		"site.insights.mobile":      "Móvil",
		"site.insights.desktop":     "Escritorio",
		"site.insights.score":       "Puntuación de rendimiento",

		"site.insights.error":       "Google no devolvió un informe.",
		"site.insights.quota":       "Se agotó la cuota de PageSpeed. Usa una clave propia o abre Google.",
		"site.insights.key.error":   "Comprueba la clave y los permisos en Google Cloud.",
		"site.insights.audit.error": "Lighthouse no completó la medición.",
		"site.insights.google":      "Abrir PageSpeed Insights en Google",
		"site.insights.key.set":     "Guardada",
		"site.dns.hint":             "Conecta un token con Zone Read y DNS Edit para las zonas que quieras gestionar.",
		"site.dns.error":            "Cloudflare no completó la solicitud. Revisa el token y el registro.",
		"page.cloudflare-dns":       "Cloudflare DNS",
		"site.dns.legacy":           "Usar una conexión existente del sitio",
		"site.dns.open":             "Abrir zona",
		"site.dns.connect":          "Conectar Cloudflare",
		"site.dns.disconnect":       "Desconectar",
		"site.dns.add":              "Añadir registro DNS",
		"site.dns.value":            "Valor",
		"site.dns.priority":         "Prioridad",
		"site.dns.confirm":          "Confirma la eliminación",
		"term.history.notice":       "Los administradores pueden consultar los comandos de Bash durante 72 horas.",
		"term.history":              "Historial de comandos",
		"term.history.retention":    "Comandos de Bash de las últimas 72 horas. Horas en UTC.",
		"term.history.empty":        "No hay comandos registrados.",
		"term.history.error":        "No se pudo leer el historial.",
	} {
		es[k] = v
	}
}
