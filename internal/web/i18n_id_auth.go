package web

// English text of the sign-in, first-run and not-found pages.
func init() {
	for k, v := range map[string]string{
		"notfound.description":     "Alamat ini tidak ada atau telah berubah. Periksa URL atau kembali ke beranda.",
		"setup.description":        "Ini adalah satu-satunya akun yang digunakan untuk masuk ke Mini Panel. Pilih nama pengguna dan kata sandi Anda.",
		"setup.password.hint":      "Minimal 12 karakter. Anda bisa menggunakan frasa sandi.",
		"login.code.hint":          "Masukkan kode 6 digit dari aplikasi autentikator Anda.",
		"login.description":        "Gunakan akun administrator Anda untuk melanjutkan.",
		"notfound.document.title":  "Halaman tidak ditemukan - Mini Panel",
		"setup.username.hint":      "hanya huruf kecil, angka, dan tanda hubung",
		"setup.submit":             "Buat akun dan masuk",
		"notfound.heading":         "Halaman ini tidak dapat ditemukan",
		"login.document.title":     "Masuk - Mini Panel",
		"setup.heading":            "Buat akun Anda.",
		"foot.cpu":                 "%s CPU",
		"foot.ram":                 "%s RAM",
		"login.heading":            "Masuk ke panel Anda.",
		"setup.document.title":     "Siapkan Mini Panel",
		"notfound.back":            "Kembali",
		"setup.badge":              "PENGATURAN AWAL",
		"login.code.heading":       "Masukkan kode verifikasi Anda.",
		"setup.password.confirm":   "Konfirmasi kata sandi",
		"setup.locked":             "Buka halaman ini dengan tautan penyiapan yang dicetak di akhir instalasi. Jika Anda tidak memilikinya lagi, masuk ke server melalui SSH dan jalankan:",
		"setup.locked.hint":        "Tautan ini hanya berfungsi sampai akun pertama dibuat.",
		"notfound.home":            "Ke beranda",
		"auth.username":            "Nama pengguna",
		"auth.password.show.label": "Tampilkan kata sandi",
		"auth.skip":                "Lompat ke formulir",
		"auth.code":                "Kode verifikasi",
		"auth.signin":              "Masuk",
		"auth.confirm":             "Konfirmasi",
		"auth.password":            "Kata sandi",
		"auth.password.show":       "Tampilkan",
		"auth.password.hide":       "Sembunyikan",
		"language.label":           "Bahasa",
	} {
		id[k] = v
	}
}
