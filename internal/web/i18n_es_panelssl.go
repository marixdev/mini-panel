package web

// English text of the certificate card of the security page: the certificate of the panel and of the database browser, which share one.
func init() {
	for k, v := range map[string]string{
		"psl.title":            "Certificado SSL del panel",
		"psl.sub":              "El panel y phpMyAdmin comparten un certificado, lo que elimina las advertencias del navegador en ambos puertos al acceder por dominio.",
		"psl.mode.selfsigned":  "Autofirmado",
		"psl.mode.letsencrypt": "Let's Encrypt",
		"psl.mode.custom":      "Certificado personalizado",
		"psl.selfsigned.d":     "El panel usa un certificado autofirmado, lo que provoca advertencias en el navegador. Apunte un dominio a este servidor y emita un certificado más abajo.",
		"psl.domain":           "Dominio",
		"psl.urls":             "Direcciones de acceso",
		"psl.panel":            "Panel",
		"psl.pma":              "phpMyAdmin",
		"psl.notcover":         "El certificado actual no cubre este dominio.",
		"psl.auto":             "Let's Encrypt, renovado automáticamente 30 días antes del vencimiento mediante el temporizador de renovación de los sitios web.",
		"psl.manual":           "Los certificados personalizados no se renuevan automáticamente. Sustitúyalo antes de que caduque.",
		"psl.le.title":         "Emitir con Let's Encrypt",
		"psl.le.desc":          "Gratis. El panel comprueba el DNS, abre un bloque de servidor nginx en el puerto 80 para la verificación e instala el certificado para ambos puertos.",
		"psl.le.btn":           "Emitir certificado",
		"psl.le.replace":       "Reemitir",
		"psl.le.hint":          "Apunte el registro A del dominio a %s y abra el puerto 80 a Internet, también en el firewall de su proveedor. Use un dominio distinto para el panel.",
		"psl.own.title":        "Usar certificado personalizado",
		"psl.own.desc":         "Pegue un certificado comprado o emitido externamente que cubra el dominio indicado arriba.",
		"psl.own.btn":          "Instalar certificado",
		"psl.relogin":          "Tras el cambio, abra el panel con el nuevo dominio e inicie sesión de nuevo. Las sesiones están vinculadas a su dirección original.",
		"psl.off.title":        "Volver al certificado autofirmado",
		"psl.off.warn":         "El panel dejará de responder en este dominio. El acceso seguirá disponible por IP con un certificado autofirmado.",
		"psl.off.btn":          "Usar certificado autofirmado",
		"psl.fail":             "Acción no completada",
		"psl.err.domain":       "Introduce un dominio en minúsculas que contenga un punto, p. ej. panel.example.com. No se admiten direcciones IP.",
		"psl.err.nokey":        "Pega la clave privada del certificado.",
		"psl.err.site":         "Este dominio pertenece a un sitio web. Usa un nombre distinto para el panel, p. ej. panel.example.com.",
		"psl.err.dns":          "El dominio no apunta a este servidor. Revisa el registro A y vuelve a intentarlo en unos minutos.",
		"act.psl.le":           "Emitir certificado Let's Encrypt para el panel",
		"act.psl.custom":       "Instalar certificado personalizado para el panel",
		"act.psl.off":          "Restaurar el certificado autofirmado del panel",
	} {
		es[k] = v
	}
}
