package web

// English text of the terminal.
func init() {
	for k, v := range map[string]string{
		"tab.terminal":              "Terminal",
		"term.hint":                 "Web sitesi hesabıyla oturum açıldı.",
		"term.connecting":           "Bağlanılıyor…",
		"term.connected":            "Bağlandı",
		"term.closed":               "Oturum sona erdi",
		"term.failed":               "Bağlantı başarısız",
		"term.off":                  "Önce şu sekmeden bu web sitesi için SSH/SFTP erişimini etkinleştirin:",
		"term.loginfail":            "Web sitesi hesabıyla oturum açılamıyor. SSH/SFTP sekmesindeki panel anahtarını kontrol edin.",
		"term.toomany":              "Çok fazla terminal açık. Bazılarını kapatıp tekrar deneyin.",
		"term.snippets":             "Kayıtlı komutlar",
		"term.snippets.add":         "Yeni kayıtlı komut",
		"term.snippets.insert":      "Terminale ekle",
		"term.snippets.invalid":     "Bir ad ve kontrol karakteri içermeyen tek satırlık bir komut girin.",
		"term.snippets.unavailable": "Sunucuda komutlar okunamadı veya kaydedilemedi.",
		"site.insights.hint":        "Siteyi Google Lighthouse ile ölçün.",
		"site.insights.open":        "Performansı ölç",
		"site.insights.mobile":      "Mobil",
		"site.insights.desktop":     "Masaüstü",
		"site.insights.score":       "Performans puanı",

		"site.insights.error":       "Google rapor döndürmedi.",
		"site.insights.quota":       "PageSpeed kotası doldu. Kendi API anahtarınızı kullanın veya Google’da açın.",
		"site.insights.key.error":   "Google Cloud’da API anahtarını ve izinleri kontrol edin.",
		"site.insights.audit.error": "Lighthouse ölçümü tamamlayamadı.",
		"site.insights.google":      "PageSpeed Insights’ı Google’da aç",
		"site.insights.key.set":     "Kaydedildi",
		"site.dns.hint":             "Yönetilecek bölgeler için Zone Read ve DNS Edit izinleri olan bir API belirteci bağlayın.",
		"site.dns.error":            "Cloudflare isteği başarısız. Belirteci ve kaydı kontrol edin.",
		"page.cloudflare-dns":       "Cloudflare DNS",
		"site.dns.legacy":           "Mevcut site bağlantısını kullan",
		"site.dns.open":             "Bölgeyi aç",
		"site.dns.connect":          "Cloudflare bağla",
		"site.dns.disconnect":       "Bağlantıyı kes",
		"site.dns.add":              "DNS kaydı ekle",
		"site.dns.value":            "Değer",
		"site.dns.priority":         "Öncelik",
		"site.dns.confirm":          "Silmeyi onayla",
		"term.history.notice":       "Yöneticiler Bash komutlarını 72 saate kadar görebilir.",
		"term.history":              "Komut geçmişi",
		"term.history.retention":    "Son 72 saatin Bash komutları. Saatler UTC olarak gösterilir.",
		"term.history.empty":        "Kaydedilmiş komut yok.",
		"term.history.error":        "Geçmiş okunamadı.",
	} {
		tr[k] = v
	}
}
