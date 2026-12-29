package web

func init() {
	for k, v := range map[string]string{
		"action.group.site_extensions": "Cambiar extensiones PHP",
		"page.action2fa":               "Confirmar acción",
		"action.title":                 "Protección de acciones",
		"action.scope":                 "Alcance de protección",
		"action.login":                 "Solo inicio de sesión",
		"action.advanced":              "Inicio de sesión y acciones seleccionadas",
		"action.choose":                "Acciones protegidas",
		"action.scopehint":             "Elige las operaciones que requieren un código nuevo. Los permisos existentes siguen vigentes.",
		"action.fresh":                 "Usa un código nuevo. No se pueden reutilizar los códigos usados.",
		"action.save":                  "Guardar protección",
		"action.saved":                 "Protección guardada",
		"action.invalid":               "Elige un alcance válido y al menos una acción.",
		"action.expired":               "La confirmación caducó o no es válida. Inicia de nuevo la acción.",
		"action.locked":                "Demasiados intentos o acciones pendientes. Inténtalo más tarde.",
		"action.wrong":                 "Código inválido o utilizado. Espera al siguiente código.",
		"action.confirmhint":           "Revisa la operación antes de introducir el código. La confirmación caduca en dos minutos.",
		"action.confirm":               "Verificar y continuar",
		"action.group.site_create":     "Crear sitios web",
		"action.group.site_delete":     "Eliminar sitios web",
		"action.group.site_kind":       "Cambiar tipo de sitio",
		"action.group.db_delete":       "Eliminar bases de datos",
		"action.group.db_password":     "Cambiar contraseñas de bases de datos",
		"action.group.backup_restore":  "Restaurar copias de seguridad",
		"action.group.vhost":           "Editar configuración de Nginx",
		"action.group.terminal":        "Abrir terminal",
		"action.group.ssh":             "Gestionar acceso SSH/SFTP",
		"action.group.users":           "Gestionar cuentas y permisos",
		"action.group.password":        "Cambiar contraseña de cuenta",
		"action.group.security":        "Cambiar ajustes de seguridad",
		"action.group.services":        "Gestionar servicios",
		"action.group.update":          "Actualizar Mini Panel",
		"action.group.uninstall":       "Desinstalar Mini Panel",
	} {
		es[k] = v
	}
}
