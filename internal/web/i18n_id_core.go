package web

// English text of the shell of every page: the name, the navigation, the sign-in form and the errors of the first-run page.
func init() {
	for k, v := range map[string]string{
		"app.name":         "Mini Panel",
		"theme.toggle":     "Ganti tema terang/gelap",
		"nav.main":         "Navigasi utama",
		"nav.skip":         "Langsung ke konten",
		"login.title":      "Masuk",
		"login.wrong":      "Nama pengguna atau kata sandi salah.",
		"login.locked":     "Terlalu banyak percobaan gagal. Coba lagi dalam %d detik.",
		"page.login":       "Masuk",
		"page.setup":       "Siapkan Mini Panel",
		"page.notfound":    "Halaman tidak ditemukan",
		"setup.err.user":   "Nama pengguna tidak valid. Gunakan huruf kecil, angka, tanda hubung, atau garis bawah, diawali huruf.",
		"setup.err.short":  "Kata sandi harus berisi minimal %d karakter.",
		"setup.err.long":   "Kata sandi terlalu panjang (maksimum 256 karakter).",
		"setup.err.match":  "Kata sandi tidak cocok.",
		"setup.err.hash":   "Tidak dapat melakukan hash kata sandi. Silakan coba lagi.",
		"setup.err.nosave": "Tidak dapat menyimpan akun: penyimpanan akun belum dikonfigurasi.",
		"setup.err.write":  "Tidak dapat menyimpan akun: %s",
	} {
		id[k] = v
	}
}
