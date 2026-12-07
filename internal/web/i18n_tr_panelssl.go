package web

// English text of the certificate card of the security page: the certificate of the panel and of the database browser, which share one.
func init() {
	for k, v := range map[string]string{
		"psl.title":            "Panel SSL sertifikası",
		"psl.sub":              "Panel ve phpMyAdmin tek bir sertifikayı paylaşır; alan adıyla erişildiğinde her iki bağlantı noktasında da tarayıcı uyarıları ortadan kalkar.",
		"psl.mode.selfsigned":  "Otomatik imzalı",
		"psl.mode.letsencrypt": "Let's Encrypt",
		"psl.mode.custom":      "Özel sertifika",
		"psl.selfsigned.d":     "Panel, tarayıcı uyarılarına neden olan otomatik imzalı bir sertifika kullanıyor. Bir alan adını bu sunucuya yönlendirin ve aşağıdan sertifika alın.",
		"psl.domain":           "Alan adı",
		"psl.urls":             "Erişim adresleri",
		"psl.panel":            "Panel",
		"psl.pma":              "phpMyAdmin",
		"psl.notcover":         "Geçerli sertifika bu alan adını kapsamıyor.",
		"psl.auto":             "Let's Encrypt, web sitesi yenileme zamanlayıcısı kullanılarak son kullanma tarihinden 30 gün önce otomatik olarak yenilenir.",
		"psl.manual":           "Özel sertifikalar otomatik olarak yenilenmez. Süresi dolmadan önce değiştirin.",
		"psl.le.title":         "Let's Encrypt ile oluştur",
		"psl.le.desc":          "Ücretsiz. Panel DNS'i kontrol eder, doğrulama için 80 numaralı bağlantı noktasında bir nginx sunucu bloğu açar ve sertifikayı her iki bağlantı noktası için kurar.",
		"psl.le.btn":           "Sertifika oluştur",
		"psl.le.replace":       "Yeniden oluştur",
		"psl.le.hint":          "Alan adının A kaydını %s adresine yönlendirin ve sağlayıcınızın güvenlik duvarı dahil olmak üzere 80 numaralı bağlantı noktasını İnternet'e açın. Panel için ayrı bir alan adı kullanın.",
		"psl.own.title":        "Özel sertifika kullan",
		"psl.own.desc":         "Yukarıdaki alan adını kapsayan, satın alınmış veya harici olarak düzenlenmiş bir sertifikayı yapıştırın.",
		"psl.own.btn":          "Sertifikayı kur",
		"psl.relogin":          "Değiştirdikten sonra paneli yeni alan adıyla açın ve tekrar oturum açın. Oturumlar özgün adrese bağlıdır.",
		"psl.off.title":        "Otomatik imzalı sertifikaya dön",
		"psl.off.warn":         "Panel bu alan adında yanıt vermeyi durduracak. Erişim, otomatik imzalı sertifikayla IP üzerinden devam edecek.",
		"psl.off.btn":          "Otomatik imzalı sertifikayı kullan",
		"psl.fail":             "İşlem tamamlanmadı",
		"psl.err.domain":       "Nokta içeren küçük harfli bir alan adı girin, ör. panel.example.com. IP adresleri desteklenmez.",
		"psl.err.nokey":        "Sertifikanın özel anahtarını yapıştırın.",
		"psl.err.site":         "Bu alan adı bir web sitesine ait. Panel için ayrı bir ad kullanın, ör. panel.example.com.",
		"psl.err.dns":          "Alan adı bu sunucuya yönlenmiyor. A kaydını kontrol edin ve birkaç dakika sonra tekrar deneyin.",
		"act.psl.le":           "Panel için Let's Encrypt sertifikası oluştur",
		"act.psl.custom":       "Panel için özel sertifika kur",
		"act.psl.off":          "Panelin otomatik imzalı sertifikasını geri yükle",
	} {
		tr[k] = v
	}
}
