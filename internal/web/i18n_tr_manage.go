package web

// English text of the site list button and the cards at the end of the Overview tab.
func init() {
	for k, v := range map[string]string{
		"sites.manage": "Yönet",
		"ov.del.title": "Web sitesini sil",
		"ov.del.d":     "Bu web sitesinin dosyalarını, veritabanlarını, sistem hesabını ve yapılandırmasını kalıcı olarak silin. Bu işlem geri alınamaz.",
		"ov.del.btn":   "Web sitesini sil",
		"ps.title":     "Web sitesi hızlandırma",
		"ps.sub":       "Kodunuzu değiştirmeden daha hızlı sayfalar için HTML, CSS ve JS dosyalarını otomatik olarak küçültün ve görselleri sunucuda optimize edin.",
		"ps.on":        "Etkin",
		"ps.off":       "Devre dışı",
		"ps.gzip":      "HTML, CSS ve JS dosyalarını tarayıcıya göndermeden önce küçültün ve sıkıştırın",
		"ps.cache":     "Boyutu azaltmak için görselleri optimize edin ve dönüştürün (PNG→JPEG/WebP)",
		"ps.btn.on":    "Hızlandırmayı etkinleştir",
		"ps.btn.off":   "Hızlandırmayı devre dışı bırak",
		"ps.note":      "Optimize edilen dosyalar önbelleğe alınır. İlk istek daha yavaş olabilir; sonraki istekler daha hızlıdır.",
		"ps.custom":    "Bu web sitesi, vHost sekmesinde özel bir nginx yapılandırması kullanıyor. pagespeed yönergelerini oraya ekleyin veya varsayılan yapılandırmayı geri yükleyin.",
		"act.speed":    "%s web sitesinin hızlandırma ayarlarını değiştir",
	} {
		tr[k] = v
	}
}
