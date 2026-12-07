package web

// English text of the page that adds the DNS records of a mail domain to Cloudflare.
func init() {
	for k, v := range map[string]string{
		"page.emailcf":          "DNS'i Cloudflare ile ekle",
		"act.mail.cf":           "%s posta alan adı için DNS kayıtlarını Cloudflare'e ekle",
		"mail.cf.btn":           "DNS'i Cloudflare ile ekle",
		"mail.cf.back":          "E-postaya dön",
		"mail.cf.title":         "DNS kayıtlarını Cloudflare'e ekle",
		"mail.cf.sub":           "%s alan adı Cloudflare ad sunucularını kullanıyor. Panel aşağıdaki kayıtları sizin için ekleyebilir.",
		"mail.cf.recs":          "Eklenecek kayıtlar",
		"mail.cf.hostnote":      "%s posta ana bilgisayar adının A kaydı yoksa ve bu sunucunun genel bir IP'si varsa, proxy'siz bir A kaydı da eklenir. Mevcut kayıtlar korunur.",
		"mail.cf.token.title":   "Panelin bu alan adının DNS'ini düzenlemesine izin verin",
		"mail.cf.step1.a":       "Cloudflare'in API belirteci oluşturma sayfasını açın:",
		"mail.cf.step2":         "Create Token'ı, ardından Edit zone DNS şablonunu seçin.",
		"mail.cf.step3":         "Zone Resources altında %s bölgesini seçin. Gerekli izinler: Zone · DNS · Edit ve Zone · Zone · Read.",
		"mail.cf.step4":         "Belirteci oluşturun ve aşağıya yapıştırın. Kullandıktan sonra Cloudflare'de silin.",
		"mail.cf.token":         "API belirteci",
		"mail.cf.token.hint":    "Yalnızca bu işlem için kullanılır ve sunucuda asla saklanmaz.",
		"mail.cf.add":           "Kayıtları ekle",
		"mail.cf.zone":          "Bölge: %s",
		"mail.cf.st.added":      "Eklendi",
		"mail.cf.st.exists":     "Zaten var",
		"mail.cf.st.conflict":   "Mevcut kayıtla çakışıyor",
		"mail.cf.st.failed":     "Başarısız",
		"mail.cf.nohostip":      "Herkese açık IP algılanmadı; %s için A kaydı eklenmedi. Lütfen manuel olarak ekleyin.",
		"mail.cf.conflict":      "Mevcut bir kayıt çakışıyor. Panel onu üzerine yazmaz veya silmez. Cloudflare'de inceleyip manuel olarak değiştirin.",
		"mail.cf.err.token":     "Geçersiz API belirteci. 20–128 harf, rakam, alt çizgi veya tire kullanın.",
		"mail.cf.err.nodomain":  "Bu alan adı posta sunucusuna eklenmemiş.",
		"mail.cf.err.badtoken":  "Cloudflare bu API belirtecini reddetti. Belirteci kontrol edin.",
		"mail.cf.err.noperm":    "Belirteç izinleri yetersiz. Doğru bölge için Zone · DNS · Edit ve Zone · Zone · Read izinlerini verin.",
		"mail.cf.err.nozone":    "Belirteç bu alan adı için bir bölgeye erişemiyor. Oluştururken doğru bölgeyi seçin.",
		"mail.cf.err.ratelimit": "Cloudflare istek sınırına ulaşıldı. Bir dakika sonra tekrar deneyin.",
		"mail.cf.err.network":   "Bu sunucudan Cloudflare'e bağlanılamıyor.",
		"mail.cf.err.off":       "Önce posta sunucusunu etkinleştirin.",
	} {
		tr[k] = v
	}
}
