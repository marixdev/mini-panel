package web

// English text of the shell of every page: the name, the navigation, the sign-in form and the errors of the first-run page.
func init() {
	for k, v := range map[string]string{
		"app.name":         "Mini Panel",
		"theme.toggle":     "Переключить светлую/тёмную тему",
		"nav.main":         "Основная навигация",
		"nav.skip":         "Перейти к содержимому",
		"login.title":      "Вход",
		"login.wrong":      "Неверное имя пользователя или пароль.",
		"login.locked":     "Слишком много неудачных попыток. Повторите через %d сек.",
		"page.login":       "Вход",
		"page.setup":       "Настройка Mini Panel",
		"page.notfound":    "Страница не найдена",
		"setup.err.user":   "Недопустимое имя пользователя. Используйте строчные буквы, цифры, дефисы или подчёркивания, начиная с буквы.",
		"setup.err.short":  "Пароль должен содержать не менее %d символов.",
		"setup.err.long":   "Пароль слишком длинный (максимум 256 символов).",
		"setup.err.match":  "Пароли не совпадают.",
		"setup.err.hash":   "Не удалось хешировать пароль. Повторите попытку.",
		"setup.err.nosave": "Не удалось сохранить учётную запись: хранилище учётных записей не настроено.",
		"setup.err.write":  "Не удалось сохранить учётную запись: %s",
	} {
		ru[k] = v
	}
}
