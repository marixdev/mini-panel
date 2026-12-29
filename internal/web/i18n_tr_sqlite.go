package web

func init() {
	for k, v := range map[string]string{
		"sqlite.note":         "SQLite veritabanları herkese açık web kök dizininin dışında saklanır ve yeni imzalı yedeklere dahil edilir. Tarayıcıdan düzenleme henüz kullanılamıyor.",
		"sqlite.restore.new":  "Yeni veritabanı kimliği",
		"sqlite.confirm.site": "Site adını doğrulayın",
	} {
		tr[k] = v
	}
}
