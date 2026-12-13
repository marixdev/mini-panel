package web

func init() {
	for k, v := range map[string]string{
		"kind.go":           "Go / binario Linux",
		"new.desc.go":       "Ejecuta una aplicación HTTP compilada para Linux, en Go u otro lenguaje, como servicio del sitio.",
		"new.go.entry":      "Ruta del ejecutable dentro de la raíz del sitio. La aplicación escucha en 127.0.0.1 en el puerto de la variable PORT.",
		"go.run.hint":       "Sube el ejecutable con el gestor de archivos, concede permiso de ejecución a la cuenta del sitio y aplica la configuración.",
		"page.benix":        "Benix",
		"benix.intro":       "Instala Benix %s desde GitHub. El sitio y la API comparten un dominio.",
		"benix.deploy":      "Desplegar Benix",
		"benix.apply":       "Aplicar y reiniciar",
		"benix.empty":       "No hay un sitio Benix configurado.",
		"benix.dns":         "Apunta el dominio a este servidor y emite un certificado en la pestaña SSL del sitio.",
		"benix.benchmark":   "Prueba de rendimiento del VPS",
		"benix.local":       "Mide la CPU, la memoria y el disco de este VPS. El resultado se conserva en esta sesión durante 30 minutos, salvo que lo publiques.",
		"benix.running":     "Prueba en curso. La página se actualiza automáticamente.",
		"benix.disk":        "Rendimiento del disco",
		"benix.average":     "Promedio",
		"benix.round":       "Prueba %d",
		"benix.seq.write":   "Escritura secuencial",
		"benix.seq.read":    "Lectura secuencial",
		"benix.latency":     "Latencia",
		"benix.block":       "Tamaño de bloque",
		"benix.read.iops":   "IOPS de lectura",
		"benix.write.iops":  "IOPS de escritura",
		"benix.read.bw":     "Caudal de lectura",
		"benix.write.bw":    "Caudal de escritura",
		"benix.network":     "Velocidad de red",
		"benix.endpoint":    "Servidor de prueba",
		"benix.download":    "Descarga",
		"benix.upload":      "Subida",
		"benix.run":         "Ejecutar prueba",
		"benix.metric":      "Métrica",
		"benix.value":       "Resultado",
		"benix.public":      "Ver informe público",
		"benix.publish":     "Publicar resultado",
		"benix.needs.https": "Despliega Benix y habilita HTTPS para publicar este resultado.",
		"benix.expired":     "El resultado caducó, se reemplazó o ya se está publicando.",
	} {
		es[k] = v
	}
}
