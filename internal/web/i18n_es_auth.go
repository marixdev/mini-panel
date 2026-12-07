package web

// English text of the sign-in, first-run and not-found pages.
func init() {
	for k, v := range map[string]string{
		"notfound.description":     "Esta dirección no existe o ha cambiado. Comprueba la URL o vuelve a la página de inicio.",
		"setup.description":        "Esta es la única cuenta que se usa para iniciar sesión en Mini Panel. Elige tu nombre de usuario y contraseña.",
		"setup.password.hint":      "Al menos 12 caracteres. Puedes usar una frase de contraseña.",
		"login.code.hint":          "Introduce el código de 6 dígitos de tu aplicación de autenticación.",
		"login.description":        "Usa tu cuenta de administrador para continuar.",
		"notfound.document.title":  "Página no encontrada - Mini Panel",
		"setup.username.hint":      "solo letras minúsculas, números y guiones",
		"setup.submit":             "Crear cuenta e iniciar sesión",
		"notfound.heading":         "No se pudo encontrar esta página",
		"login.document.title":     "Iniciar sesión - Mini Panel",
		"setup.heading":            "Crea tu cuenta.",
		"foot.cpu":                 "%s CPU",
		"foot.ram":                 "%s RAM",
		"login.heading":            "Inicia sesión en tu panel.",
		"setup.document.title":     "Configurar Mini Panel",
		"notfound.back":            "Volver",
		"setup.badge":              "CONFIGURACIÓN INICIAL",
		"login.code.heading":       "Introduce tu código de verificación.",
		"setup.password.confirm":   "Confirmar contraseña",
		"setup.locked":             "Abre esta página con el enlace de configuración que se muestra al final de la instalación. Si ya no lo tienes, inicia sesión en el servidor por SSH y ejecuta:",
		"setup.locked.hint":        "El enlace solo funciona hasta que se crea la primera cuenta.",
		"notfound.home":            "Ir a la página de inicio",
		"auth.username":            "Usuario",
		"auth.password.show.label": "Mostrar contraseña",
		"auth.skip":                "Ir al formulario",
		"auth.code":                "Código de verificación",
		"auth.signin":              "Iniciar sesión",
		"auth.confirm":             "Confirmar",
		"auth.password":            "Contraseña",
		"auth.password.show":       "Mostrar",
		"auth.password.hide":       "Ocultar",
		"language.label":           "Idioma",
	} {
		es[k] = v
	}
}
