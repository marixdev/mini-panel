package web

func init() {
	for k, v := range map[string]string{
		"page.activation":         "Активация Mini Panel",
		"activation.description":  "Привяжите этот VPS к учётной записи Mini Panel Community.",
		"activation.active":       "Активировано",
		"activation.servers":      "Мои серверы",
		"activation.instructions": "Скопируйте код, подтвердите его в учётной записи Community и проверьте активацию.",
		"activation.link":         "Открыть активацию Community",
		"activation.poll":         "Проверить активацию",
		"activation.privacy":      "Используются только операционная система и защищённый идентификатор IP сервера. Локальные пароли и данные сайтов не отправляются.",
		"activation.begin":        "Начать бесплатную активацию",
		"activation.unavailable":  "Активация временно недоступна. Повторите попытку.",
		"activation.expired":      "Срок действия кода истёк. Начните заново.",
	} {
		ru[k] = v
	}
}
