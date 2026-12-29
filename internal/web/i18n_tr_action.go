package web

func init() {
	for k, v := range map[string]string{
		"action.group.site_extensions": "PHP uzantılarını değiştir",
		"page.action2fa":               "İşlemi onayla",
		"action.title":                 "İşlem koruması",
		"action.scope":                 "Koruma kapsamı",
		"action.login":                 "Yalnızca giriş",
		"action.advanced":              "Giriş ve seçilen işlemler",
		"action.choose":                "Korunan işlemler",
		"action.scopehint":             "Yeni kod gerektiren işlemleri seçin. Mevcut izinler geçerli kalır.",
		"action.fresh":                 "Yeni kod kullanın. Kullanılmış kodlar tekrar kullanılamaz.",
		"action.save":                  "Korumayı kaydet",
		"action.saved":                 "İşlem koruması kaydedildi",
		"action.invalid":               "Geçerli kapsam ve en az bir işlem seçin.",
		"action.expired":               "Onayın süresi doldu veya geçersiz. İşlemi yeniden başlatın.",
		"action.locked":                "Çok fazla deneme veya bekleyen işlem var. Daha sonra tekrar deneyin.",
		"action.wrong":                 "Kod geçersiz veya kullanılmış. Sonraki kodu bekleyin.",
		"action.confirmhint":           "Kodu girmeden önce işlemi kontrol edin. Onay iki dakika içinde sona erer.",
		"action.confirm":               "Doğrula ve devam et",
		"action.group.site_create":     "Web sitesi oluştur",
		"action.group.site_delete":     "Web sitesi sil",
		"action.group.site_kind":       "Site türünü değiştir",
		"action.group.db_delete":       "Veritabanı sil",
		"action.group.db_password":     "Veritabanı parolalarını değiştir",
		"action.group.backup_restore":  "Yedekleri geri yükle",
		"action.group.vhost":           "Nginx yapılandırmasını düzenle",
		"action.group.terminal":        "Terminal aç",
		"action.group.ssh":             "SSH/SFTP erişimini yönet",
		"action.group.users":           "Kullanıcıları ve izinleri yönet",
		"action.group.password":        "Hesap parolasını değiştir",
		"action.group.security":        "Güvenlik ayarlarını değiştir",
		"action.group.services":        "Hizmetleri yönet",
		"action.group.update":          "Mini Panel'i güncelle",
		"action.group.uninstall":       "Mini Panel'i kaldır",
	} {
		tr[k] = v
	}
}
