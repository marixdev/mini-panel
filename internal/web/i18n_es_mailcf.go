package web

// English text of the page that adds the DNS records of a mail domain to Cloudflare.
func init() {
	for k, v := range map[string]string{
		"page.emailcf":          "Añadir DNS mediante Cloudflare",
		"act.mail.cf":           "Añadir a Cloudflare los registros DNS del dominio de correo %s",
		"mail.cf.btn":           "Añadir DNS mediante Cloudflare",
		"mail.cf.back":          "Volver a Correo",
		"mail.cf.title":         "Añadir registros DNS a Cloudflare",
		"mail.cf.sub":           "El dominio %s usa los servidores de nombres de Cloudflare. El panel puede añadir por usted los registros siguientes.",
		"mail.cf.recs":          "Registros que se añadirán",
		"mail.cf.hostnote":      "Si el nombre de host de correo %s no tiene registro A y este servidor tiene una IP pública, también se añade un registro A sin proxy. Los registros existentes se conservan.",
		"mail.cf.token.title":   "Permitir que el panel edite el DNS de este dominio",
		"mail.cf.step1.a":       "Abra la página de creación de tokens de API de Cloudflare:",
		"mail.cf.step2":         "Elija Create Token y luego la plantilla Edit zone DNS.",
		"mail.cf.step3":         "En Zone Resources, seleccione la zona %s. Permisos necesarios: Zone · DNS · Edit y Zone · Zone · Read.",
		"mail.cf.step4":         "Cree el token y péguelo abajo. Elimínelo en Cloudflare después de usarlo.",
		"mail.cf.token":         "Token de API",
		"mail.cf.token.hint":    "Se usa solo para esta operación y nunca se almacena en el servidor.",
		"mail.cf.add":           "Añadir registros",
		"mail.cf.zone":          "Zona: %s",
		"mail.cf.st.added":      "Añadido",
		"mail.cf.st.exists":     "Ya existe",
		"mail.cf.st.conflict":   "Entra en conflicto con un registro existente",
		"mail.cf.st.failed":     "Error",
		"mail.cf.nohostip":      "No se detectó ninguna IP pública; no se añadió el registro A de %s. Añádalo manualmente.",
		"mail.cf.conflict":      "Existe un registro en conflicto. El panel no lo sobrescribe ni lo elimina. Revíselo y cámbielo manualmente en Cloudflare.",
		"mail.cf.err.token":     "Token de API no válido. Use entre 20 y 128 letras, números, guiones bajos o guiones.",
		"mail.cf.err.nodomain":  "Este dominio no se ha añadido al servidor de correo.",
		"mail.cf.err.badtoken":  "Cloudflare rechazó este token de API. Compruebe el token.",
		"mail.cf.err.noperm":    "Permisos del token insuficientes. Conceda Zone · DNS · Edit y Zone · Zone · Read para la zona correcta.",
		"mail.cf.err.nozone":    "El token no puede acceder a ninguna zona de este dominio. Seleccione la zona correcta al crearlo.",
		"mail.cf.err.ratelimit": "Se alcanzó el límite de solicitudes de Cloudflare. Inténtelo de nuevo en un minuto.",
		"mail.cf.err.network":   "No se puede conectar con Cloudflare desde este servidor.",
		"mail.cf.err.off":       "Primero active el servidor de correo.",
	} {
		es[k] = v
	}
}
