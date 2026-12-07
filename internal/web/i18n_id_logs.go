package web

// English text of the Logs tab of a website.
func init() {
	for k, v := range map[string]string{
		"tab.logs":        "Log",
		"log.title":       "Log situs web",
		"log.sub":         "Baris log terbaru, yang terbaru di bagian bawah. Hanya baca.",
		"log.kinds":       "Jenis log",
		"log.kind.access": "Akses",
		"log.kind.error":  "Kesalahan",
		"log.kind.app":    "Aplikasi",
		"log.search":      "Tampilkan hanya baris yang berisi",
		"log.search.ph":   "mis. 404, alamat IP, atau path",
		"log.lines":       "Baris",
		"log.show":        "Tampilkan",
		"log.size":        "Ukuran file penuh",
		"log.matched":     "Baris yang cocok",
		"log.truncated":   "File besar: hanya mencari di bagian akhir",
		"log.view":        "Isi log",
		"log.missing":     "Belum ada log di %s. Log dibuat saat situs web menerima permintaan pertamanya.",
		"log.empty":       "Log kosong.",
		"log.nomatch":     "Tidak ada baris yang cocok di bagian akhir log ini.",
		"log.hint":        "Log akses mencatat permintaan; log kesalahan mencatat error nginx. Log aplikasi Node dan Python berasal dari layanan situs web. Log dirotasi setiap hari dan 14 salinan disimpan.",
		"log.err.query":   "Teks pencarian tidak valid; filter tidak diterapkan.",
	} {
		id[k] = v
	}
}
