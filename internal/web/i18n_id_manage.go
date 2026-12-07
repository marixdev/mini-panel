package web

// English text of the site list button and the cards at the end of the Overview tab.
func init() {
	for k, v := range map[string]string{
		"sites.manage": "Kelola",
		"ov.del.title": "Hapus situs web",
		"ov.del.d":     "Menghapus secara permanen file, database, akun sistem, dan konfigurasi situs web ini. Tindakan ini tidak dapat dibatalkan.",
		"ov.del.btn":   "Hapus situs web",
		"ps.title":     "Akselerasi situs web",
		"ps.sub":       "Minify HTML, CSS, dan JS serta optimalkan gambar secara otomatis di server agar halaman lebih cepat tanpa mengubah kode Anda.",
		"ps.on":        "Aktif",
		"ps.off":       "Nonaktif",
		"ps.gzip":      "Minify dan kompres HTML, CSS, dan JS sebelum dikirim ke browser",
		"ps.cache":     "Optimalkan dan konversi gambar (PNG→JPEG/WebP) untuk memperkecil ukuran",
		"ps.btn.on":    "Aktifkan akselerasi",
		"ps.btn.off":   "Nonaktifkan akselerasi",
		"ps.note":      "File yang dioptimalkan disimpan dalam cache. Permintaan pertama mungkin lebih lambat; permintaan berikutnya lebih cepat.",
		"ps.custom":    "Situs web ini menggunakan konfigurasi nginx kustom di tab vHost. Tambahkan direktif pagespeed di sana atau pulihkan konfigurasi default.",
		"act.speed":    "Ubah pengaturan akselerasi untuk situs web %s",
	} {
		id[k] = v
	}
}
