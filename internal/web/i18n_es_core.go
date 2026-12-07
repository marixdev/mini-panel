package web

// English text of the shell of every page: the name, the navigation, the sign-in form and the errors of the first-run page.
func init() {
	for k, v := range map[string]string{
		"app.name":         "Mini Panel",
		"theme.toggle":     "Cambiar entre tema claro y oscuro",
		"nav.main":         "Navegación principal",
		"nav.skip":         "Saltar al contenido",
		"login.title":      "Iniciar sesión",
		"login.wrong":      "Nombre de usuario o contraseña incorrectos.",
		"login.locked":     "Demasiados intentos fallidos. Inténtelo de nuevo en %d segundos.",
		"page.login":       "Iniciar sesión",
		"page.setup":       "Configurar Mini Panel",
		"page.notfound":    "Página no encontrada",
		"setup.err.user":   "Nombre de usuario no válido. Use letras minúsculas, números, guiones o guiones bajos, y empiece por una letra.",
		"setup.err.short":  "La contraseña debe tener al menos %d caracteres.",
		"setup.err.long":   "La contraseña es demasiado larga (máximo 256 caracteres).",
		"setup.err.match":  "Las contraseñas no coinciden.",
		"setup.err.hash":   "No se pudo generar el hash de la contraseña. Inténtelo de nuevo.",
		"setup.err.nosave": "No se puede guardar la cuenta: el almacenamiento de cuentas no está configurado.",
		"setup.err.write":  "No se pudo guardar la cuenta: %s",
	} {
		es[k] = v
	}
}
