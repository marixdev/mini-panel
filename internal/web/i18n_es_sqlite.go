package web

func init() {
	for k, v := range map[string]string{
		"page.sqlitebrowse":     "SQLite",
		"sqlite.browser.open":   "Explorar",
		"sqlite.browser.note":   "Vista de solo lectura: hasta 50 tablas, 20 columnas y 20 filas. Los valores largos se recortan.",
		"sqlite.browser.tables": "Tablas",
		"sqlite.browser.error":  "No se pudo abrir la vista de SQLite.",
		"sqlite.note":           "Las bases SQLite se guardan fuera del directorio web público y se incluyen en las nuevas copias firmadas. La edición desde el navegador aún no está disponible.",
		"sqlite.restore.new":    "Nuevo ID de base de datos",
		"sqlite.confirm.site":   "Confirmar nombre del sitio",
	} {
		es[k] = v
	}
}
