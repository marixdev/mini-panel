package web

// English text of the site list button and the cards at the end of the Overview tab.
func init() {
	for k, v := range map[string]string{
		"sites.manage": "Administrar",
		"ov.del.title": "Eliminar sitio web",
		"ov.del.d":     "Elimina de forma permanente los archivos, las bases de datos, la cuenta del sistema y la configuración de este sitio web. Esta acción no se puede deshacer.",
		"ov.del.btn":   "Eliminar sitio web",
		"ps.title":     "Aceleración del sitio web",
		"ps.sub":       "Minimiza automáticamente HTML, CSS y JS y optimiza las imágenes en el servidor para que las páginas carguen más rápido sin cambiar su código.",
		"ps.on":        "Activada",
		"ps.off":       "Desactivada",
		"ps.gzip":      "Minimizar y comprimir HTML, CSS y JS antes de enviarlos al navegador",
		"ps.cache":     "Optimizar y convertir imágenes (PNG→JPEG/WebP) para reducir su tamaño",
		"ps.btn.on":    "Activar aceleración",
		"ps.btn.off":   "Desactivar aceleración",
		"ps.note":      "Los archivos optimizados se guardan en caché. La primera solicitud puede ser más lenta; las siguientes son más rápidas.",
		"ps.custom":    "Este sitio web usa una configuración personalizada de nginx en la pestaña vHost. Añada allí las directivas de pagespeed o restaure la configuración predeterminada.",
		"act.speed":    "Cambiar los ajustes de aceleración del sitio web %s",
	} {
		es[k] = v
	}
}
