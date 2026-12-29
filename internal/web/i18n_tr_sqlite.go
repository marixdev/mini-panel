package web

func init() {
	for k, v := range map[string]string{
		"page.sqlitebrowse":     "SQLite",
		"sqlite.browser.open":   "Görüntüle",
		"sqlite.browser.note":   "Salt okunur önizleme: en fazla 50 tablo, 20 sütun ve 20 satır. Uzun değerler kısaltılır.",
		"sqlite.browser.tables": "Tablolar",
		"sqlite.browser.error":  "SQLite önizlemesi açılamadı.",
		"sqlite.note":           "SQLite veritabanları herkese açık web kök dizininin dışında saklanır ve yeni imzalı yedeklere dahil edilir. Tarayıcıdan düzenleme henüz kullanılamıyor.",
		"sqlite.restore.new":    "Yeni veritabanı kimliği",
		"sqlite.confirm.site":   "Site adını doğrulayın",
	} {
		tr[k] = v
	}
}
