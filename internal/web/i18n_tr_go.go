package web

func init() {
	for k, v := range map[string]string{
		"kind.go":      "Go / Linux ikili dosyası",
		"new.desc.go":  "Go veya başka bir dilde derlenmiş Linux HTTP uygulamasını site hizmeti olarak çalıştırın.",
		"new.go.entry": "Site kökü içindeki yürütülebilir dosyanın yolu. Uygulama 127.0.0.1 adresinde PORT ortam değişkenindeki bağlantı noktasını dinler.",
		"go.run.hint":  "Dosyayı Dosya Yöneticisi ile yükleyin, site hesabına çalıştırma izni verin ve ayarları uygulayarak hizmeti başlatın.",
	} {
		tr[k] = v
	}
}
