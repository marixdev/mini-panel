package web

func init() {
	for k, v := range map[string]string{
		"kind.go":      "Go / binario Linux",
		"new.desc.go":  "Ejecuta una aplicación HTTP compilada para Linux, en Go u otro lenguaje, como servicio del sitio.",
		"new.go.entry": "Ruta del ejecutable dentro de la raíz del sitio. La aplicación escucha en 127.0.0.1 en el puerto de la variable PORT.",
		"go.run.hint":  "Sube el ejecutable con el gestor de archivos, concede permiso de ejecución a la cuenta del sitio y aplica la configuración.",
		"page.benix":   "Benix",
		"benix.intro":  "Instala Benix %s desde GitHub. El sitio y la API comparten un dominio.",
		"benix.deploy": "Desplegar Benix",
		"benix.apply":  "Aplicar y reiniciar",
		"benix.empty":  "No hay un sitio Benix configurado.",
		"benix.dns":    "Apunta el dominio a este servidor y emite un certificado en la pestaña SSL del sitio.",
	} {
		es[k] = v
	}
}
