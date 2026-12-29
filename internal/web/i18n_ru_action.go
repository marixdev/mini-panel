package web

func init() {
	for k, v := range map[string]string{
		"action.group.site_extensions": "Изменить расширения PHP",
		"page.action2fa":               "Подтверждение действия",
		"action.title":                 "Защита действий",
		"action.scope":                 "Область защиты",
		"action.login":                 "Только вход",
		"action.advanced":              "Вход и выбранные действия",
		"action.choose":                "Защищённые действия",
		"action.scopehint":             "Выберите операции, требующие нового кода. Существующие права сохраняются.",
		"action.fresh":                 "Используйте новый код. Использованные коды нельзя применять повторно.",
		"action.save":                  "Сохранить защиту",
		"action.saved":                 "Защита сохранена",
		"action.invalid":               "Выберите допустимую область защиты и хотя бы одно действие.",
		"action.expired":               "Подтверждение истекло или недействительно. Начните действие заново.",
		"action.locked":                "Слишком много попыток или ожидающих действий. Повторите позже.",
		"action.wrong":                 "Неверный или использованный код. Дождитесь следующего кода.",
		"action.confirmhint":           "Проверьте операцию перед вводом кода. Подтверждение истекает через две минуты.",
		"action.confirm":               "Подтвердить и продолжить",
		"action.group.site_create":     "Создание сайтов",
		"action.group.site_delete":     "Удаление сайтов",
		"action.group.site_kind":       "Изменение типа сайта",
		"action.group.db_delete":       "Удаление баз данных",
		"action.group.db_password":     "Изменение паролей баз данных",
		"action.group.backup_restore":  "Восстановление резервных копий",
		"action.group.vhost":           "Изменение конфигурации Nginx",
		"action.group.terminal":        "Открытие терминала",
		"action.group.ssh":             "Управление доступом SSH/SFTP",
		"action.group.users":           "Управление учётными записями и правами",
		"action.group.password":        "Изменение пароля аккаунта",
		"action.group.security":        "Изменение настроек безопасности",
		"action.group.services":        "Управление службами",
		"action.group.update":          "Обновление Mini Panel",
		"action.group.uninstall":       "Удаление Mini Panel",
	} {
		ru[k] = v
	}
}
