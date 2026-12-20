package web

func init() {
	for k, v := range map[string]string{
		"kind.change":      "Site türünü değiştir",
		"kind.target":      "Yeni site türü",
		"kind.configure":   "Yapılandır",
		"kind.change.hint": "Önce uygulama dosyalarını hazırlayın. Statik türden geçişte otomatik dağıtım duraklatılır.",
		"kind.change.port": "Varsayılan soket veya otomatik port için boş bırakın.",

		"kind.go":      "Go / Linux ikili dosyası",
		"new.desc.go":  "Go veya başka bir dilde derlenmiş Linux HTTP uygulamasını site hizmeti olarak çalıştırın.",
		"new.go.entry": "Site kökü içindeki yürütülebilir dosyanın yolu. Uygulama 127.0.0.1 adresinde PORT ortam değişkenindeki bağlantı noktasını dinler.",
		"go.run.hint":  "Dosyayı Dosya Yöneticisi ile yükleyin, site hesabına çalıştırma izni verin ve ayarları uygulayarak hizmeti başlatın.",
	} {
		tr[k] = v
	}
}
