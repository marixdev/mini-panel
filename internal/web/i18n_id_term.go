package web

// English text of the terminal.
func init() {
	for k, v := range map[string]string{
		"tab.terminal":              "Terminal",
		"term.hint":                 "Masuk sebagai akun situs web. Panel tidak menyimpan apa yang Anda ketik atau lihat di sini.",
		"term.connecting":           "Menghubungkan…",
		"term.connected":            "Terhubung",
		"term.closed":               "Sesi berakhir",
		"term.failed":               "Koneksi gagal",
		"term.off":                  "Aktifkan dulu akses SSH/SFTP untuk situs web ini di tab",
		"term.loginfail":            "Tidak dapat masuk sebagai akun situs web. Periksa kunci panel di tab SSH/SFTP.",
		"term.toomany":              "Terlalu banyak terminal terbuka. Tutup beberapa lalu coba lagi.",
		"term.snippets":             "Perintah tersimpan",
		"term.snippets.hint":        "Disimpan di browser ini untuk situs dan akun panel ini. Sisipkan di prompt shell, periksa, lalu tekan Enter.",
		"term.snippets.insert":      "Sisipkan ke terminal",
		"term.snippets.invalid":     "Masukkan nama dan perintah satu baris tanpa karakter kontrol.",
		"term.snippets.unavailable": "Perintah tidak dapat dibaca atau disimpan di browser ini.",
	} {
		id[k] = v
	}
}
