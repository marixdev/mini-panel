package web

func init() {
	for k, v := range map[string]string{
		"alpine.site.local":          "Site HTTP hizmetine yalnızca bu sunucudan (loopback) erişilebilir.",
		"alpine.ssh.local":           "SSH/SFTP hizmetine yalnızca bu sunucudan erişilebilir. Uzaktan dosya erişimi için paneldeki Dosya Yöneticisi veya Terminali kullanın.",
		"alpine.backup.note":         "Günlük yerel yedekler en az 512 MiB RAM olan profillerde kullanılabilir; daha küçük profiller elle yedekleme kullanır. Geri yükleme arşivlenen dosya ve tabloların üzerine yazar, ilgisiz yeni dosyaları korur.",
		"alpine.ssl.local":           "Yalnızca özel sertifikalar kullanılabilir. HTTPS hizmetine yalnızca bu sunucudan erişilebilir; otomatik sertifika alma ve yenileme kullanılamaz.",
		"alpine.website.unsupported": "Seçilen site türü, PHP sürümü veya uygulama desteklenmiyor. Alpine üzerinde PHP uygulamaları, yerel PHP 8.3–8.5 gerektirir.",
		"alpine.webmail.local":       "Webmail yalnızca yerel arabirimde dinler. SSH tüneli kullanın veya kapatıp genel erişimi açıkça etkinleştirin.",
		"alpine.webmail.public":      "Webmail'e uzaktan erişime izin ver (HTTPS bağlantı noktasına sunucu ve sağlayıcı güvenlik duvarlarında izin verilmelidir)",
		"alpine.runtime.title":       "Uygulama çalışma ortamları",
	} {
		tr[k] = v
	}
}
