package web

// English text of the vHost tab.
func init() {
	for k, v := range map[string]string{
		"tab.vhost":        "vHost",
		"vh.title":         "Web sitesi nginx yapılandırması",
		"vh.sub":           "Bu web sitesinin nginx sunucu bloğunu doğrudan düzenleyin. Panel, yüklemeden önce nginx -t çalıştırır.",
		"vh.custom.badge":  "Özel yapılandırma",
		"vh.default.badge": "Panel tarafından oluşturuldu",
		"vh.custom.warn":   "Bu web sitesi özel yapılandırmanızı kullanıyor. Varsayılanı geri yükleyene kadar alan adı, SSL ve yönlendirme değişiklikleri reddedilir. Let's Encrypt yenilemesi yine de çalışır.",
		"vh.default.hint":  "Panel bu yapılandırmayı web sitesinin alan adı, SSL ve ayarlarından oluşturur. Düzenlemeleri kaydetmek web sitesini özel sürümünüze geçirir.",
		"vh.text":          "Yapılandırma",
		"vh.hint":          "En fazla %d KB. nginx -t başarısız olursa çalışan yapılandırma korunur.",
		"vh.hint.ssl":      "SSL etkin: Let's Encrypt sertifikayı yenileyebilsin diye location /.well-known/acme-challenge/ bölümünü koruyun.",
		"vh.save":          "Kaydet ve uygula",
		"vh.reset.title":   "Varsayılan yapılandırmayı geri yükle",
		"vh.reset.warn":    "Özel yapılandırmanız silinecek ve mevcut ayarlardan yeniden oluşturulacak. Önce düzenlemelerinizi başka bir yere kopyalayın.",
		"vh.reset.btn":     "Varsayılanı geri yükle",
		"act.vhost.save":   "%s web sitesi için nginx yapılandırmasını kaydet",
		"act.vhost.reset":  "%s web sitesi için nginx yapılandırmasını sıfırla",
		"vh.fail":          "Yapılandırma kaydedilmedi",
		"vh.err.check":     "Geçersiz yapılandırma: %s.",
		"vh.err.nginx":     "Uygulanamadı. Çalışan yapılandırma korundu; aşağıdaki nginx hatalarına bakın.",
		"vh.err.custom":    "Web sitesi özel nginx yapılandırması kullanırken bu işlem kullanılamaz. Önce vHost sekmesinden varsayılanı geri yükleyin.",
	} {
		tr[k] = v
	}
}
