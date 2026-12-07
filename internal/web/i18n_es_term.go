package web

// English text of the terminal.
func init() {
	for k, v := range map[string]string{
		"tab.terminal":    "Terminal",
		"term.hint":       "Sesión iniciada como la cuenta del sitio web. El panel no guarda lo que escribe ni lo que ve aquí.",
		"term.connecting": "Conectando…",
		"term.connected":  "Conectado",
		"term.closed":     "Sesión finalizada",
		"term.failed":     "Error de conexión",
		"term.off":        "Primero active el acceso SSH/SFTP para este sitio web en la pestaña",
		"term.loginfail":  "No se puede iniciar sesión como la cuenta del sitio web. Revise la clave del panel en la pestaña SSH/SFTP.",
		"term.toomany":    "Hay demasiados terminales abiertos. Cierre algunos e inténtelo de nuevo.",
	} {
		es[k] = v
	}
}
