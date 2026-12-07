package web

// English text of the web mail card of a website.
func init() {
	for k, v := range map[string]string{
		"act.webmail":  "Ubah webmail untuk situs web %s",
		"wm.title":     "Webmail di domain ini",
		"wm.sub":       "Baca dan kirim email di path /webmail/ situs web ini. Tidak perlu domain atau sertifikat tambahan. Juga berfungsi di subdomain.",
		"wm.on":        "Aktif",
		"wm.off":       "Nonaktif",
		"wm.btn.on":    "Aktifkan webmail",
		"wm.btn.off":   "Nonaktifkan webmail",
		"wm.note":      "Masuk dengan alamat email lengkap dan kata sandi kotak surat dari domain mana pun. Webmail berbagi origin dengan situs web: kerentanan pada situs web dapat mengekspos email ke penyerang. Aktifkan hanya pada situs web tepercaya.",
		"wm.needs.ssl": "Aktifkan SSL untuk situs web ini terlebih dahulu; kata sandi tidak boleh dimasukkan melalui koneksi yang tidak aman.",
		"wm.custom":    "Situs web ini menggunakan vHost kustom. Tambahkan konfigurasi /webmail/ secara manual.",
		"wm.err.ssl":   "Aktifkan SSL terlebih dahulu: webmail memerlukan HTTPS.",
		"wm.err.off":   "Aktifkan server email dan webmail di halaman Email terlebih dahulu.",
		"wm.err.old":   "Versi webmail yang terpasang tidak mendukung /webmail/. Nonaktifkan lalu aktifkan kembali webmail di halaman Email untuk memperbarui.",
	} {
		id[k] = v
	}
}
