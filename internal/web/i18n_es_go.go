package web

func init() {
	for k, v := range map[string]string{
		"kind.change":      "Cambiar tipo de sitio",
		"kind.target":      "Nuevo tipo de sitio",
		"kind.configure":   "Configurar",
		"kind.change.hint": "Prepara primero los archivos de la aplicación. Al salir del tipo estático se pausa el despliegue automático.",
		"kind.change.port": "Deja este campo vacío para usar el socket predeterminado o un puerto automático.",

		"kind.go":      "Go / binario Linux",
		"new.desc.go":  "Ejecuta una aplicación HTTP compilada para Linux, en Go u otro lenguaje, como servicio del sitio.",
		"new.go.entry": "Ruta del ejecutable dentro de la raíz del sitio. La aplicación escucha en 127.0.0.1 en el puerto de la variable PORT.",
		"go.run.hint":  "Sube el ejecutable con el gestor de archivos, concede permiso de ejecución a la cuenta del sitio y aplica la configuración.",
	} {
		es[k] = v
	}
}
