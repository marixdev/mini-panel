package web

func init() {
	for k, v := range map[string]string{
		"page.activation":         "Mini Panel’i etkinleştir",
		"activation.description":  "Bu VPS’yi Mini Panel Community hesabınıza bağlayın.",
		"activation.active":       "Etkinleştirildi",
		"activation.servers":      "Sunucularım",
		"activation.instructions": "Kodu kopyalayın, Community hesabınızda onaylayın ve etkinleştirmeyi kontrol edin.",
		"activation.link":         "Community etkinleştirmesini aç",
		"activation.poll":         "Etkinleştirmeyi kontrol et",
		"activation.privacy":      "Yalnızca işletim sistemi ve korunan sunucu IP tanımlayıcısı kullanılır. Yerel parolalar veya web sitesi verileri gönderilmez.",
		"activation.begin":        "Ücretsiz etkinleştirmeyi başlat",
		"activation.unavailable":  "Etkinleştirme geçici olarak kullanılamıyor. Tekrar deneyin.",
		"activation.expired":      "Etkinleştirme kodunun süresi doldu. Yeniden başlayın.",
	} {
		tr[k] = v
	}
}
