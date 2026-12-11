package web

// English text of the terminal.
func init() {
	for k, v := range map[string]string{
		"tab.terminal":              "Terminal",
		"term.hint":                 "Masuk sebagai akun situs web.",
		"term.connecting":           "Menghubungkan…",
		"term.connected":            "Terhubung",
		"term.closed":               "Sesi berakhir",
		"term.failed":               "Koneksi gagal",
		"term.off":                  "Aktifkan dulu akses SSH/SFTP untuk situs web ini di tab",
		"term.loginfail":            "Tidak dapat masuk sebagai akun situs web. Periksa kunci panel di tab SSH/SFTP.",
		"term.toomany":              "Terlalu banyak terminal terbuka. Tutup beberapa lalu coba lagi.",
		"term.snippets":             "Perintah tersimpan",
		"term.snippets.add":         "Perintah tersimpan baru",
		"term.snippets.insert":      "Sisipkan ke terminal",
		"term.snippets.invalid":     "Masukkan nama dan perintah satu baris tanpa karakter kontrol.",
		"term.snippets.unavailable": "Perintah tidak dapat dibaca atau disimpan di server.",
		"site.insights.hint":        "Ukur situs dengan Google Lighthouse.",
		"site.insights.open":        "Uji performa",
		"site.insights.mobile":      "Seluler",
		"site.insights.desktop":     "Desktop",
		"site.insights.score":       "Skor performa",

		"site.insights.error":       "Google tidak mengembalikan laporan.",
		"site.insights.quota":       "Kuota PageSpeed habis. Gunakan kunci API sendiri atau buka Google.",
		"site.insights.key.error":   "Periksa kunci API dan izinnya di Google Cloud.",
		"site.insights.audit.error": "Lighthouse tidak menyelesaikan pengukuran.",
		"site.insights.google":      "Buka PageSpeed Insights di Google",
		"site.insights.key.set":     "Tersimpan",
		"site.dns.hint":             "Hubungkan token API dengan Zone Read dan DNS Edit untuk zona yang ingin dikelola.",
		"site.dns.error":            "Permintaan Cloudflare gagal. Periksa token dan rekaman.",
		"page.cloudflare-dns":       "Cloudflare DNS",
		"site.dns.legacy":           "Gunakan koneksi situs yang sudah ada",
		"site.dns.open":             "Buka zona",
		"site.dns.connect":          "Hubungkan Cloudflare",
		"site.dns.disconnect":       "Putuskan sambungan",
		"site.dns.add":              "Tambah rekaman DNS",
		"site.dns.value":            "Nilai",
		"site.dns.priority":         "Prioritas",
		"site.dns.confirm":          "Konfirmasi penghapusan",
		"term.history.notice":       "Administrator dapat melihat perintah Bash hingga 72 jam.",
		"term.history":              "Riwayat perintah",
		"term.history.retention":    "Perintah Bash selama 72 jam terakhir. Waktu dalam UTC.",
		"term.history.empty":        "Belum ada perintah tercatat.",
		"term.history.error":        "Riwayat tidak dapat dibaca.",
	} {
		id[k] = v
	}
}
