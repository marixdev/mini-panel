package web

func init() {
	for k, v := range map[string]string{
		"page.dashboard":        "Resumen",
		"ui.operations":         "Operaciones",
		"ui.protection":         "Protección",
		"ui.observability":      "Monitoreo",
		"ui.system":             "Sistema",
		"ui.keys":               "Atajos de teclado",
		"ui.keys.single":        "Activar los atajos de una sola tecla",
		"ui.search":             "Búsqueda rápida",
		"ui.search.placeholder": "Buscar una página o un sitio web…",
		"ui.search.empty":       "No hay resultados coincidentes.",
		"ui.close":              "Cerrar",
		"ui.open.source":        "Panel de control de código abierto",
		"ui.recent":             "Actividad reciente",
		"ui.server":             "Información del servidor",
		"ui.os":                 "Sistema operativo",
		"ui.view.all":           "Ver todo",
	} {
		es[k] = v
	}
}
