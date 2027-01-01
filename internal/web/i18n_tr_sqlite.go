package web

func init() {
	for k, v := range map[string]string{
		"page.sqlitebrowse":       "SQLite",
		"sqlite.browser.open":     "Yönet",
		"sqlite.browser.note":     "Düzenlemek için bağlantılı bir hücre seçin. Önizleme: en fazla 50 tablo, 20 sütun ve 20 satır; uzun değerler kısaltılır.",
		"sqlite.browser.tables":   "Tablolar",
		"sqlite.browser.error":    "SQLite önizlemesi açılamadı.",
		"sqlite.note":             "SQLite veritabanları özeldir ve yeni imzalı yedeklere dahildir.",
		"sqlite.restore.new":      "Yeni veritabanı kimliği",
		"sqlite.confirm.site":     "Site adını doğrulayın",
		"sqlite.path":             "Veritabanı yolu",
		"sqlite.path.copy":        "Yolu kopyala",
		"sqlite.unavailable":      "Önce Hizmetler bölümünden SQLite'ı kurun.",
		"sqlite.remove.warn":      "Kalıcı silme. Önce uygulamaları durdurun, bağlantıları kapatın ve yedek alın. Journal veya WAL dosyaları silmeyi engeller.",
		"sqlite.edit":             "Değişikliği kaydet",
		"sqlite.value":            "Değer",
		"sqlite.edit.unsupported": "Bu hücre düzenlenemez (ikili veri, üretilen sütun veya 4096 bayttan büyük).",
		"sqlite.edit.error":       "Kaydedilemedi. Yenileyip tekrar deneyin.",
	} {
		tr[k] = v
	}
}
