package web

func init() {
	for k, v := range map[string]string{
		"page.support":        "Pusat dukungan",
		"support.activate":    "Aktifkan Mini Panel untuk menggunakan dukungan.",
		"support.unavailable": "Dukungan sementara tidak tersedia. Coba lagi.",
		"support.staff":       "Tim dukungan",
		"support.you":         "Anda",
		"support.reply":       "Balas",
		"support.privacy":     "Jangan sertakan kata sandi, kunci pribadi, atau data situs web sensitif.",
		"support.send":        "Kirim",
		"support.new":         "Tiket baru",
		"support.subject":     "Subjek",
		"support.message":     "Jelaskan masalah",
		"support.tickets":     "Tiket saya",
		"support.empty":       "Belum ada tiket.",
	} {
		id[k] = v
	}
}
