package web

func init() {
	for k, v := range map[string]string{
		"page.dashboard":        "Обзор",
		"ui.operations":         "Управление",
		"ui.protection":         "Защита",
		"ui.observability":      "Мониторинг",
		"ui.system":             "Система",
		"ui.keys":               "Горячие клавиши",
		"ui.keys.single":        "Включить одноклавишные сочетания",
		"ui.search":             "Быстрый поиск",
		"ui.search.placeholder": "Найти страницу или сайт…",
		"ui.search.empty":       "Совпадений нет.",
		"ui.close":              "Закрыть",
		"ui.open.source":        "Панель управления с открытым кодом",
		"ui.recent":             "Недавние действия",
		"ui.server":             "Информация о сервере",
		"ui.os":                 "Операционная система",
		"ui.view.all":           "Показать всё",
	} {
		ru[k] = v
	}
}
