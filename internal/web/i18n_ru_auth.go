package web

// English text of the sign-in, first-run and not-found pages.
func init() {
	for k, v := range map[string]string{
		"notfound.description":     "Этот адрес не существует или был изменён. Проверьте URL или вернитесь на главную страницу.",
		"setup.description":        "Это единственная учётная запись для входа в Mini Panel. Выберите имя пользователя и пароль.",
		"setup.password.hint":      "Не менее 12 символов. Можно использовать парольную фразу.",
		"login.code.hint":          "Введите 6-значный код из приложения-аутентификатора.",
		"login.description":        "Для продолжения используйте учётную запись администратора.",
		"notfound.document.title":  "Страница не найдена - Mini Panel",
		"setup.username.hint":      "только строчные буквы, цифры и дефисы",
		"setup.submit":             "Создать учётную запись и войти",
		"notfound.heading":         "Страница не найдена",
		"login.document.title":     "Вход - Mini Panel",
		"setup.heading":            "Создайте свою учётную запись.",
		"foot.cpu":                 "%s CPU",
		"foot.ram":                 "%s RAM",
		"login.heading":            "Войдите в свою панель.",
		"setup.document.title":     "Настройка Mini Panel",
		"notfound.back":            "Назад",
		"setup.badge":              "НАЧАЛЬНАЯ НАСТРОЙКА",
		"login.code.heading":       "Введите код подтверждения.",
		"setup.password.confirm":   "Подтвердите пароль",
		"setup.locked":             "Откройте эту страницу по ссылке настройки, выведенной в конце установки. Если у вас её больше нет, войдите на сервер по SSH и выполните:",
		"setup.locked.hint":        "Ссылка действует только до создания первой учётной записи.",
		"notfound.home":            "На главную страницу",
		"auth.username":            "Имя пользователя",
		"auth.password.show.label": "Показать пароль",
		"auth.skip":                "Перейти к форме",
		"auth.code":                "Код подтверждения",
		"auth.signin":              "Войти",
		"auth.confirm":             "Подтвердить",
		"auth.password":            "Пароль",
		"auth.password.show":       "Показать",
		"auth.password.hide":       "Скрыть",
		"language.label":           "Язык",
	} {
		ru[k] = v
	}
}
