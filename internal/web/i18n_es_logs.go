package web

// English text of the Logs tab of a website.
func init() {
	for k, v := range map[string]string{
		"tab.logs":        "Registros",
		"log.title":       "Registros del sitio web",
		"log.sub":         "Últimas líneas del registro, las más recientes al final. Solo lectura.",
		"log.kinds":       "Tipo de registro",
		"log.kind.access": "Acceso",
		"log.kind.error":  "Error",
		"log.kind.app":    "Aplicación",
		"log.search":      "Mostrar solo líneas que contengan",
		"log.search.ph":   "p. ej. 404, una dirección IP o una ruta",
		"log.lines":       "Líneas",
		"log.show":        "Mostrar",
		"log.size":        "Tamaño total del archivo",
		"log.matched":     "Líneas coincidentes",
		"log.truncated":   "Archivo grande: solo se busca en el final",
		"log.view":        "Contenido del registro",
		"log.missing":     "Aún no hay registro en %s. Se crea cuando el sitio web recibe su primera solicitud.",
		"log.empty":       "El registro está vacío.",
		"log.nomatch":     "No hay líneas coincidentes en el final de este registro.",
		"log.hint":        "Los registros de acceso guardan las solicitudes; los registros de error guardan los errores de nginx. Los registros de aplicaciones Node y Python provienen del servicio del sitio web. Los registros rotan a diario y se conservan 14 copias.",
		"log.err.query":   "Texto de búsqueda no válido; no se aplicó el filtro.",
	} {
		es[k] = v
	}
}
