package web

// English text of the terminal.
func init() {
	for k, v := range map[string]string{
		"tab.terminal":              "Терминал",
		"term.hint":                 "Вы вошли как учётная запись сайта.",
		"term.connecting":           "Подключение…",
		"term.connected":            "Подключено",
		"term.closed":               "Сеанс завершён",
		"term.failed":               "Не удалось подключиться",
		"term.off":                  "Сначала включите доступ по SSH/SFTP для этого сайта на вкладке",
		"term.loginfail":            "Не удаётся войти как учётная запись сайта. Проверьте ключ панели на вкладке SSH/SFTP.",
		"term.toomany":              "Открыто слишком много терминалов. Закройте некоторые и повторите попытку.",
		"term.snippets":             "Сохранённые команды",
		"term.snippets.add":         "Новая сохранённая команда",
		"term.snippets.insert":      "Вставить в терминал",
		"term.snippets.invalid":     "Введите имя и однострочную команду без управляющих символов.",
		"term.snippets.unavailable": "Не удалось прочитать или сохранить команды на сервере.",
		"site.insights.hint":        "Измерьте производительность сайта с Google Lighthouse.",
		"site.insights.open":        "Проверить производительность",
		"site.insights.mobile":      "Мобильные",
		"site.insights.desktop":     "Компьютеры",
		"site.insights.score":       "Оценка производительности",

		"site.insights.error":       "Google не вернул отчёт.",
		"site.insights.quota":       "Квота PageSpeed исчерпана. Используйте свой ключ API или откройте Google.",
		"site.insights.key.error":   "Проверьте ключ API и права в Google Cloud.",
		"site.insights.audit.error": "Lighthouse не завершил измерение.",
		"site.insights.google":      "Открыть PageSpeed Insights в Google",
		"site.insights.key.set":     "Сохранено",
		"site.dns.hint":             "Подключите API-токен с правами Zone Read и DNS Edit для нужных зон.",
		"site.dns.error":            "Запрос к Cloudflare не выполнен. Проверьте токен и запись.",
		"page.cloudflare-dns":       "Cloudflare DNS",
		"site.dns.legacy":           "Использовать существующее подключение сайта",
		"site.dns.open":             "Открыть зону",
		"site.dns.connect":          "Подключить Cloudflare",
		"site.dns.disconnect":       "Отключить",
		"site.dns.add":              "Добавить запись DNS",
		"site.dns.value":            "Значение",
		"site.dns.priority":         "Приоритет",
		"site.dns.confirm":          "Подтвердить удаление",
		"term.history.notice":       "Администраторы могут видеть команды Bash до 72 часов.",
		"term.history":              "История команд",
		"term.history.retention":    "Команды Bash за последние 72 часа. Время в UTC.",
		"term.history.empty":        "Команд пока нет.",
		"term.history.error":        "Не удалось прочитать историю.",
	} {
		ru[k] = v
	}
}
