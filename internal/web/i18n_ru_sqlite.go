package web

func init() {
	for k, v := range map[string]string{
		"page.sqlitebrowse":     "SQLite",
		"sqlite.browser.open":   "Просмотр",
		"sqlite.browser.note":   "Только чтение: до 50 таблиц, 20 столбцов и 20 строк. Длинные значения сокращаются.",
		"sqlite.browser.tables": "Таблицы",
		"sqlite.browser.error":  "Не удалось открыть просмотр SQLite.",
		"sqlite.note":           "Базы SQLite хранятся вне публичного корневого каталога сайта и включаются в новые подписанные резервные копии. Редактирование в браузере пока недоступно.",
		"sqlite.restore.new":    "Новый ID базы данных",
		"sqlite.confirm.site":   "Подтвердите имя сайта",
	} {
		ru[k] = v
	}
}
