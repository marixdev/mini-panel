package web

func init() {
	for k, v := range map[string]string{
		"ioncube.unavailable":  "ionCube no disponible",
		"ioncube.selection":    "PHP sigue disponible sin ionCube. Seleccione una versión compatible si su aplicación lo requiere.",
		"ioncube.current":      "ionCube Loader no está disponible para PHP %s.",
		"ioncube.php80":        "No se incluye un cargador compatible con PHP 8.0.",
		"ioncube.alpinearm":    "No se incluye un cargador compatible con Alpine ARM64 (musl).",
		"ioncube.alpinelegacy": "No se incluye un cargador Alpine compatible con PHP 5.6 o 7.0.",
		"ioncube.elarm":        "El cargador ARM64 antiguo es incompatible con SELinux enforcing en EL9/10.",
		"ioncube.noloader":     "Falta el cargador compatible o no superó la comprobación de ejecución.",
	} {
		es[k] = v
	}
}
