package web

// English text of the terminal.
func init() {
	for k, v := range map[string]string{
		"tab.terminal":    "Терминал",
		"term.hint":       "Вы вошли как учётная запись сайта. Панель не сохраняет то, что вы вводите и видите здесь.",
		"term.connecting": "Подключение…",
		"term.connected":  "Подключено",
		"term.closed":     "Сеанс завершён",
		"term.failed":     "Не удалось подключиться",
		"term.off":        "Сначала включите доступ по SSH/SFTP для этого сайта на вкладке",
		"term.loginfail":  "Не удаётся войти как учётная запись сайта. Проверьте ключ панели на вкладке SSH/SFTP.",
		"term.toomany":    "Открыто слишком много терминалов. Закройте некоторые и повторите попытку.",
	} {
		ru[k] = v
	}
}
