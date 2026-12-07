package web

// English text of the terminal.
func init() {
	for k, v := range map[string]string{
		"tab.terminal":    "Terminal",
		"term.hint":       "Masuk sebagai akun situs web. Panel tidak menyimpan apa yang Anda ketik atau lihat di sini.",
		"term.connecting": "Menghubungkan…",
		"term.connected":  "Terhubung",
		"term.closed":     "Sesi berakhir",
		"term.failed":     "Koneksi gagal",
		"term.off":        "Aktifkan dulu akses SSH/SFTP untuk situs web ini di tab",
		"term.loginfail":  "Tidak dapat masuk sebagai akun situs web. Periksa kunci panel di tab SSH/SFTP.",
		"term.toomany":    "Terlalu banyak terminal terbuka. Tutup beberapa lalu coba lagi.",
	} {
		id[k] = v
	}
}
