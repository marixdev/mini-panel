package web

// English text of the vHost tab.
func init() {
	for k, v := range map[string]string{
		"tab.vhost":        "vHost",
		"vh.title":         "Configuración de nginx del sitio web",
		"vh.sub":           "Edita directamente el bloque server de nginx de este sitio web. El panel ejecuta nginx -t antes de cargarlo.",
		"vh.custom.badge":  "Configuración personalizada",
		"vh.default.badge": "Generada por el panel",
		"vh.custom.warn":   "Este sitio web usa tu configuración personalizada. Los cambios de dominio, SSL y redirecciones se rechazan hasta que restaures la configuración predeterminada. La renovación de Let's Encrypt sigue funcionando.",
		"vh.default.hint":  "El panel genera esta configuración a partir del dominio, el SSL y los ajustes del sitio web. Al guardar los cambios, el sitio web pasa a usar tu versión personalizada.",
		"vh.text":          "Configuración",
		"vh.hint":          "Máximo %d KB. Si nginx -t falla, se mantiene la configuración en ejecución.",
		"vh.hint.ssl":      "SSL está activado: conserva location /.well-known/acme-challenge/ para que Let's Encrypt pueda renovar el certificado.",
		"vh.save":          "Guardar y aplicar",
		"vh.reset.title":   "Restaurar la configuración predeterminada",
		"vh.reset.warn":    "Tu configuración personalizada se descartará y se regenerará a partir de los ajustes actuales. Copia antes tus cambios en otro lugar.",
		"vh.reset.btn":     "Restaurar predeterminada",
		"act.vhost.save":   "Guardar la configuración de nginx del sitio web %s",
		"act.vhost.reset":  "Restablecer la configuración de nginx del sitio web %s",
		"vh.fail":          "Configuración no guardada",
		"vh.err.check":     "Configuración no válida: %s.",
		"vh.err.nginx":     "No se pudo aplicar. Se mantuvo la configuración en ejecución; consulta los errores de nginx a continuación.",
		"vh.err.custom":    "Esta operación no está disponible mientras el sitio web use una configuración personalizada de nginx. Primero restaura la configuración predeterminada en la pestaña vHost.",
	} {
		es[k] = v
	}
}
