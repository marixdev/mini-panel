package web

func init() {
	for k, v := range map[string]string{
		"page.support":        "Destek merkezi",
		"support.activate":    "Destek hizmetini kullanmak için Mini Panel’i etkinleştirin.",
		"support.unavailable": "Destek geçici olarak kullanılamıyor. Tekrar deneyin.",
		"support.staff":       "Destek ekibi",
		"support.you":         "Siz",
		"support.reply":       "Yanıtla",
		"support.privacy":     "Parola, özel anahtar veya hassas web sitesi verisi eklemeyin.",
		"support.send":        "Gönder",
		"support.new":         "Yeni destek talebi",
		"support.subject":     "Konu",
		"support.message":     "Sorunu açıklayın",
		"support.tickets":     "Taleplerim",
		"support.empty":       "Henüz talep yok.",
	} {
		tr[k] = v
	}
}
