package web

// English text of the vHost tab.
func init() {
	for k, v := range map[string]string{
		"tab.vhost":        "vHost",
		"vh.title":         "Konfigurasi nginx situs web",
		"vh.sub":           "Edit blok server nginx situs web ini secara langsung. Panel menjalankan nginx -t sebelum memuatnya.",
		"vh.custom.badge":  "Konfigurasi kustom",
		"vh.default.badge": "Dibuat oleh panel",
		"vh.custom.warn":   "Situs web ini menggunakan konfigurasi kustom Anda. Perubahan domain, SSL, dan pengalihan ditolak sampai Anda memulihkan konfigurasi default. Pembaruan Let's Encrypt tetap berfungsi.",
		"vh.default.hint":  "Panel membuat konfigurasi ini dari domain, SSL, dan pengaturan situs web. Menyimpan perubahan akan mengalihkan situs web ke versi kustom Anda.",
		"vh.text":          "Konfigurasi",
		"vh.hint":          "Maksimum %d KB. Jika nginx -t gagal, konfigurasi yang sedang berjalan tetap dipertahankan.",
		"vh.hint.ssl":      "SSL diaktifkan: pertahankan location /.well-known/acme-challenge/ agar Let's Encrypt dapat memperbarui sertifikat.",
		"vh.save":          "Simpan dan terapkan",
		"vh.reset.title":   "Pulihkan konfigurasi default",
		"vh.reset.warn":    "Konfigurasi kustom Anda akan dibuang dan dibuat ulang dari pengaturan saat ini. Salin perubahan Anda ke tempat lain terlebih dahulu.",
		"vh.reset.btn":     "Pulihkan default",
		"act.vhost.save":   "Simpan konfigurasi nginx untuk situs web %s",
		"act.vhost.reset":  "Atur ulang konfigurasi nginx untuk situs web %s",
		"vh.fail":          "Konfigurasi tidak disimpan",
		"vh.err.check":     "Konfigurasi tidak valid: %s.",
		"vh.err.nginx":     "Tidak dapat diterapkan. Konfigurasi yang sedang berjalan tetap dipertahankan; lihat kesalahan nginx di bawah.",
		"vh.err.custom":    "Operasi ini tidak tersedia saat situs web menggunakan konfigurasi nginx kustom. Pulihkan default di tab vHost terlebih dahulu.",
	} {
		id[k] = v
	}
}
