package web

func init() {
	for k, v := range map[string]string{
		"sqlite.note":         "Базы SQLite хранятся вне публичного корневого каталога сайта и включаются в новые подписанные резервные копии. Редактирование в браузере пока недоступно.",
		"sqlite.restore.new":  "Новый ID базы данных",
		"sqlite.confirm.site": "Подтвердите имя сайта",
	} {
		ru[k] = v
	}
}
