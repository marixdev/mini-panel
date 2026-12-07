package web

// English text of the service ports card on the firewall page.
func init() {
	for k, v := range map[string]string{
		"port.title":           "Puertos de servicio",
		"port.sub":             "Cambia SSH, el panel, phpMyAdmin o el correo web a otro puerto. El cortafuegos y fail2ban siguen el cambio.",
		"port.col.svc":         "Servicio",
		"port.col.now":         "Puerto actual",
		"port.col.new":         "Puerto nuevo",
		"port.svc.ssh":         "SSH",
		"port.svc.panel":       "Panel",
		"port.svc.pma":         "phpMyAdmin",
		"port.svc.webmail":     "Correo web",
		"port.none":            "No instalado",
		"port.pma.none":        "Instala antes phpMyAdmin en la página Servicios.",
		"port.webmail.none":    "Disponible una vez instalado el panel.",
		"port.webmail.off":     "(se usa cuando el correo web esté activado)",
		"port.busy":            "Termina primero el cambio anterior.",
		"port.change":          "Cambiar",
		"port.cancel":          "Cancelar, mantener el puerto anterior",
		"port.open":            "Abrir el panel en el puerto %d",
		"port.wait.ssh":        "SSH ahora escucha en %s y también en %s.",
		"port.wait.ssh.d":      "Abre una nueva sesión SSH en el puerto %s. Cuando funcione, cierra el puerto anterior. Las sesiones abiertas se mantienen. Si no haces nada, se restaurará solo el puerto anterior pasados 10 minutos.",
		"port.finish.ssh":      "Funciona, cerrar %s",
		"port.wait.panel":      "El panel ahora responde en el puerto %d y también en %d.",
		"port.wait.panel.go":   "Abre el panel en el puerto nuevo y termina el cambio allí. El navegador volverá a advertir sobre el certificado si es autofirmado. Si no haces nada, se restaurará solo el puerto anterior pasados 10 minutos.",
		"port.wait.panel.here": "Abriste esta página en el puerto nuevo, así que funciona. Cierra el puerto anterior para terminar.",
		"port.finish.panel":    "Cerrar el puerto %d",
		"port.hint.two":        "SSH y el panel cambian en dos pasos: el puerto nuevo se abre junto al anterior, y el anterior se cierra solo después de que confirmes que el nuevo funciona.",
		"port.hint.provider":   "Si tu proveedor tiene un cortafuegos propio (grupo de seguridad), abre primero el puerto nuevo allí. El panel no puede cambiarlo.",
		"port.hint.detect":     "El puerto SSH se detecta desde sshd, incluso cuando el proveedor configuró un puerto distinto de 22. El terminal y el gestor de archivos siempre usan el puerto detectado.",
		"port.fail":            "Puerto no cambiado",
		"port.err.bad":         "Puerto no válido: %s.",
		"port.err.svc":         "Servicio desconocido.",
		"port.err.waiting":     "Otro cambio de puerto aún no ha terminado. Termínalo o cancélalo primero.",
		"act.port.set":         "Cambiar el puerto de %s a %d",
		"act.port.finish":      "Terminar el cambio de puerto de %s",
		"act.port.cancel":      "Cancelar el cambio de puerto de %s",
	} {
		es[k] = v
	}
}
