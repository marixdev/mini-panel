package web

// English text of the page that adds the DNS records of a mail domain to Cloudflare.
func init() {
	for k, v := range map[string]string{
		"page.emailcf":          "Добавить DNS через Cloudflare",
		"act.mail.cf":           "Добавить DNS-записи для почтового домена %s в Cloudflare",
		"mail.cf.btn":           "Добавить DNS через Cloudflare",
		"mail.cf.back":          "Назад к Email",
		"mail.cf.title":         "Добавление DNS-записей в Cloudflare",
		"mail.cf.sub":           "Домен %s использует серверы имён Cloudflare. Панель может добавить записи ниже за вас.",
		"mail.cf.recs":          "Записи для добавления",
		"mail.cf.hostnote":      "Если у почтового хоста %s нет A-записи, а у сервера есть публичный IP, также добавляется A-запись без проксирования. Существующие записи сохраняются.",
		"mail.cf.token.title":   "Разрешите панели изменять DNS для этого домена",
		"mail.cf.step1.a":       "Откройте страницу создания API-токена Cloudflare:",
		"mail.cf.step2":         "Выберите «Create Token», затем шаблон «Edit zone DNS».",
		"mail.cf.step3":         "В разделе Zone Resources выберите зону %s. Необходимые разрешения: Zone · DNS · Edit и Zone · Zone · Read.",
		"mail.cf.step4":         "Создайте токен и вставьте его ниже. После использования удалите его в Cloudflare.",
		"mail.cf.token":         "API-токен",
		"mail.cf.token.hint":    "Используется только для этой операции и никогда не сохраняется на сервере.",
		"mail.cf.add":           "Добавить записи",
		"mail.cf.zone":          "Зона: %s",
		"mail.cf.st.added":      "Добавлено",
		"mail.cf.st.exists":     "Уже существует",
		"mail.cf.st.conflict":   "Конфликтует с существующей записью",
		"mail.cf.st.failed":     "Не удалось",
		"mail.cf.nohostip":      "Публичный IP не обнаружен; A-запись для %s не добавлена. Добавьте её вручную.",
		"mail.cf.conflict":      "Существующая запись конфликтует. Панель не перезаписывает и не удаляет её. Проверьте и измените её вручную в Cloudflare.",
		"mail.cf.err.token":     "Недействительный API-токен. Используйте от 20 до 128 букв, цифр, символов подчёркивания или дефисов.",
		"mail.cf.err.nodomain":  "Этот домен не добавлен на почтовый сервер.",
		"mail.cf.err.badtoken":  "Cloudflare отклонил этот API-токен. Проверьте токен.",
		"mail.cf.err.noperm":    "Недостаточно прав у токена. Выдайте Zone · DNS · Edit и Zone · Zone · Read для нужной зоны.",
		"mail.cf.err.nozone":    "У токена нет доступа к зоне этого домена. При создании токена выберите нужную зону.",
		"mail.cf.err.ratelimit": "Достигнут лимит запросов Cloudflare. Повторите попытку через минуту.",
		"mail.cf.err.network":   "Не удаётся подключиться к Cloudflare с этого сервера.",
		"mail.cf.err.off":       "Сначала включите почтовый сервер.",
	} {
		ru[k] = v
	}
}
