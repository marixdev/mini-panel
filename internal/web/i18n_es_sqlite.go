package web

func init() {
	for k, v := range map[string]string{
		"page.sqlitebrowse":       "SQLite",
		"sqlite.browser.open":     "Administrar",
		"sqlite.browser.note":     "Seleccione una celda enlazada para editarla. Vista previa: hasta 50 tablas, 20 columnas y 20 filas; los valores largos se acortan.",
		"sqlite.browser.tables":   "Tablas",
		"sqlite.browser.error":    "No se pudo abrir la vista de SQLite.",
		"sqlite.note":             "Las bases SQLite son privadas y se incluyen en nuevas copias firmadas.",
		"sqlite.restore.new":      "Nuevo ID de base de datos",
		"sqlite.confirm.site":     "Confirmar nombre del sitio",
		"sqlite.path":             "Ruta de la base de datos",
		"sqlite.path.copy":        "Copiar ruta",
		"sqlite.unavailable":      "Instale SQLite primero en Servicios.",
		"sqlite.remove.warn":      "Eliminación permanente. Detenga las aplicaciones, cierre las conexiones y haga una copia de seguridad. Se rechazan archivos journal o WAL activos.",
		"sqlite.edit":             "Guardar cambio",
		"sqlite.value":            "Valor",
		"sqlite.edit.unsupported": "Esta celda no se puede editar (binaria, generada o mayor de 4096 bytes).",
		"sqlite.edit.error":       "No se pudo guardar. Recargue e inténtelo de nuevo.",
	} {
		es[k] = v
	}
}
