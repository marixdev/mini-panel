package web

func init() {
	for k, v := range map[string]string{
		"page.sqlitebrowse":       "SQLite",
		"sqlite.browser.open":     "Kelola",
		"sqlite.browser.note":     "Pilih sel bertaut untuk mengedit. Pratinjau: maksimal 50 tabel, 20 kolom dan 20 baris; nilai panjang dipersingkat.",
		"sqlite.browser.tables":   "Tabel",
		"sqlite.browser.error":    "Pratinjau SQLite tidak dapat dibuka.",
		"sqlite.note":             "Basis data SQLite bersifat privat dan disertakan dalam cadangan bertanda tangan baru.",
		"sqlite.restore.new":      "ID database baru",
		"sqlite.confirm.site":     "Konfirmasi nama situs",
		"sqlite.path":             "Jalur basis data",
		"sqlite.path.copy":        "Salin jalur",
		"sqlite.unavailable":      "Instal SQLite di Layanan terlebih dahulu.",
		"sqlite.remove.warn":      "Hapus permanen. Hentikan aplikasi, tutup koneksi, dan buat cadangan. File journal atau WAL mencegah penghapusan.",
		"sqlite.edit":             "Simpan perubahan",
		"sqlite.value":            "Nilai",
		"sqlite.edit.unsupported": "Sel tidak dapat diedit (biner, kolom otomatis, atau lebih dari 4096 byte).",
		"sqlite.edit.error":       "Perubahan gagal disimpan. Muat ulang dan coba lagi.",
	} {
		id[k] = v
	}
}
