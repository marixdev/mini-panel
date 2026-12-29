package web

func init() {
	for k, v := range map[string]string{
		"sqlite.note":         "Las bases SQLite se guardan fuera del directorio web público y se incluyen en las nuevas copias firmadas. La edición desde el navegador aún no está disponible.",
		"sqlite.restore.new":  "Nuevo ID de base de datos",
		"sqlite.confirm.site": "Confirmar nombre del sitio",
	} {
		es[k] = v
	}
}
