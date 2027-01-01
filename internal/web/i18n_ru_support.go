package web

func init() {
	for k, v := range map[string]string{
		"page.support":        "Центр поддержки",
		"support.activate":    "Активируйте Mini Panel для доступа к поддержке.",
		"support.unavailable": "Поддержка временно недоступна. Повторите попытку.",
		"support.staff":       "Команда поддержки",
		"support.you":         "Вы",
		"support.reply":       "Ответить",
		"support.privacy":     "Не указывайте пароли, закрытые ключи или конфиденциальные данные сайтов.",
		"support.send":        "Отправить",
		"support.new":         "Новое обращение",
		"support.subject":     "Тема",
		"support.message":     "Опишите проблему",
		"support.tickets":     "Мои обращения",
		"support.empty":       "Обращений пока нет.",
	} {
		ru[k] = v
	}
}
