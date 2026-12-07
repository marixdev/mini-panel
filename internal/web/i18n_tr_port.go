package web

// English text of the service ports card on the firewall page.
func init() {
	for k, v := range map[string]string{
		"port.title":           "Hizmet bağlantı noktaları",
		"port.sub":             "SSH'yi, paneli, phpMyAdmin'i veya web postayı başka bir bağlantı noktasına taşıyın. Güvenlik duvarı ve fail2ban değişikliği takip eder.",
		"port.col.svc":         "Hizmet",
		"port.col.now":         "Geçerli bağlantı noktası",
		"port.col.new":         "Yeni bağlantı noktası",
		"port.svc.ssh":         "SSH",
		"port.svc.panel":       "Panel",
		"port.svc.pma":         "phpMyAdmin",
		"port.svc.webmail":     "Web posta",
		"port.none":            "Kurulu değil",
		"port.pma.none":        "Önce Hizmetler sayfasından phpMyAdmin'i kurun.",
		"port.webmail.none":    "Panel kurulduktan sonra kullanılabilir.",
		"port.webmail.off":     "(web posta açıldığında kullanılır)",
		"port.busy":            "Önce yukarıdaki değişikliği tamamlayın.",
		"port.change":          "Değiştir",
		"port.cancel":          "İptal et, eski bağlantı noktasını koru",
		"port.open":            "Paneli %d numaralı bağlantı noktasında aç",
		"port.wait.ssh":        "SSH artık %[2]s ile birlikte %[1]s numaralı bağlantı noktasını da dinliyor.",
		"port.wait.ssh.d":      "%s numaralı bağlantı noktasında yeni bir SSH oturumu açın. Çalıştığında eski bağlantı noktasını kapatın. Açık oturumlar açık kalır. Hiçbir işlem yapılmazsa 10 dakika sonra yalnızca eski bağlantı noktası geri yüklenir.",
		"port.finish.ssh":      "Çalışıyor, %s bağlantı noktasını kapat",
		"port.wait.panel":      "Panel artık %[2]d ile birlikte %[1]d numaralı bağlantı noktasında da yanıt veriyor.",
		"port.wait.panel.go":   "Paneli yeni bağlantı noktasında açın ve değişikliği orada tamamlayın. Sertifika otomatik imzalıysa tarayıcı sertifika konusunda bir kez daha uyarır. Hiçbir işlem yapılmazsa 10 dakika sonra yalnızca eski bağlantı noktası geri yüklenir.",
		"port.wait.panel.here": "Bu sayfayı yeni bağlantı noktasında açtınız, yani çalışıyor. Tamamlamak için eski bağlantı noktasını kapatın.",
		"port.finish.panel":    "%d numaralı bağlantı noktasını kapat",
		"port.hint.two":        "SSH ve panel iki adımda değişir: yeni bağlantı noktası eskisinin yanında açılır ve eski bağlantı noktası yalnızca yeninin çalıştığını onayladıktan sonra kapanır.",
		"port.hint.provider":   "Sağlayıcınızın kendi güvenlik duvarı (güvenlik grubu) varsa yeni bağlantı noktasını önce orada açın. Panel bunu değiştiremez.",
		"port.hint.detect":     "SSH bağlantı noktası, sağlayıcı 22 dışında bir bağlantı noktası ayarlamış olsa bile sshd'den algılanır. Terminal ve dosya yöneticisi her zaman algılanan bağlantı noktasını kullanır.",
		"port.fail":            "Bağlantı noktası değiştirilmedi",
		"port.err.bad":         "Geçersiz bağlantı noktası: %s.",
		"port.err.svc":         "Bilinmeyen hizmet.",
		"port.err.waiting":     "Başka bir bağlantı noktası değişikliği henüz tamamlanmadı. Önce onu tamamlayın veya iptal edin.",
		"act.port.set":         "%s bağlantı noktasını %d olarak değiştir",
		"act.port.finish":      "%s bağlantı noktası değişikliğini tamamla",
		"act.port.cancel":      "%s bağlantı noktası değişikliğini iptal et",
	} {
		tr[k] = v
	}
}
