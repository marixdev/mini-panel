package web

func init() {
	for k, v := range map[string]string{
		"page.sqlitebrowse":     "SQLite",
		"sqlite.browser.open":   "Lihat data",
		"sqlite.browser.note":   "Pratinjau hanya baca: hingga 50 tabel, 20 kolom, dan 20 baris. Nilai panjang dipersingkat.",
		"sqlite.browser.tables": "Tabel",
		"sqlite.browser.error":  "Pratinjau SQLite tidak dapat dibuka.",
		"sqlite.note":           "Database SQLite disimpan di luar direktori web publik dan disertakan dalam cadangan baru yang ditandatangani. Pengeditan melalui browser belum tersedia.",
		"sqlite.restore.new":    "ID database baru",
		"sqlite.confirm.site":   "Konfirmasi nama situs",
	} {
		id[k] = v
	}
}
