package web

func init() {
	for k, v := range map[string]string{
		"sqlite.note":         "Database SQLite disimpan di luar direktori web publik dan disertakan dalam cadangan baru yang ditandatangani. Pengeditan melalui browser belum tersedia.",
		"sqlite.restore.new":  "ID database baru",
		"sqlite.confirm.site": "Konfirmasi nama situs",
	} {
		id[k] = v
	}
}
