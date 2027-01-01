package web

func init() {
	for k, v := range map[string]string{
		"page.sqlitebrowse":       "SQLite",
		"sqlite.browser.open":     "Управление",
		"sqlite.browser.note":     "Выберите ячейку со ссылкой для изменения. Просмотр: до 50 таблиц, 20 столбцов и 20 строк; длинные значения сокращены.",
		"sqlite.browser.tables":   "Таблицы",
		"sqlite.browser.error":    "Не удалось открыть просмотр SQLite.",
		"sqlite.note":             "Базы SQLite закрыты и включаются в новые подписанные резервные копии.",
		"sqlite.restore.new":      "Новый ID базы данных",
		"sqlite.confirm.site":     "Подтвердите имя сайта",
		"sqlite.path":             "Путь к базе",
		"sqlite.path.copy":        "Копировать путь",
		"sqlite.unavailable":      "Сначала установите SQLite в разделе служб.",
		"sqlite.remove.warn":      "Удаление навсегда. Остановите приложения, закройте соединения и сделайте резервную копию. Файлы journal или WAL препятствуют удалению.",
		"sqlite.edit":             "Сохранить изменение",
		"sqlite.value":            "Значение",
		"sqlite.edit.unsupported": "Ячейка недоступна для изменения (двоичные данные, вычисляемый столбец или более 4096 байт).",
		"sqlite.edit.error":       "Не удалось сохранить. Обновите страницу и повторите попытку.",
	} {
		ru[k] = v
	}
}
