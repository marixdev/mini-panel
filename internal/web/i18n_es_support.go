package web

func init() {
	for k, v := range map[string]string{
		"page.support":        "Centro de soporte",
		"support.activate":    "Activa Mini Panel para usar el soporte.",
		"support.unavailable": "Soporte temporalmente no disponible. Inténtalo de nuevo.",
		"support.staff":       "Equipo de soporte",
		"support.you":         "Tú",
		"support.reply":       "Responder",
		"support.privacy":     "No incluyas contraseñas, claves privadas ni datos sensibles de sitios web.",
		"support.send":        "Enviar",
		"support.new":         "Nuevo ticket",
		"support.subject":     "Asunto",
		"support.message":     "Describe el problema",
		"support.tickets":     "Mis tickets",
		"support.empty":       "Aún no hay tickets.",
	} {
		es[k] = v
	}
}
