package web

// English text of the page that adds the DNS records of a mail domain to Cloudflare.
func init() {
	for k, v := range map[string]string{
		"page.emailcf":          "Tambahkan DNS melalui Cloudflare",
		"act.mail.cf":           "Tambahkan record DNS untuk domain email %s ke Cloudflare",
		"mail.cf.btn":           "Tambahkan DNS melalui Cloudflare",
		"mail.cf.back":          "Kembali ke Email",
		"mail.cf.title":         "Tambahkan record DNS ke Cloudflare",
		"mail.cf.sub":           "Domain %s menggunakan nameserver Cloudflare. Panel dapat menambahkan record di bawah ini untuk Anda.",
		"mail.cf.recs":          "Record yang akan ditambahkan",
		"mail.cf.hostnote":      "Jika hostname email %s belum memiliki record A dan server ini memiliki IP publik, record A tanpa proxy juga akan ditambahkan. Record yang sudah ada tetap dipertahankan.",
		"mail.cf.token.title":   "Izinkan panel mengedit DNS untuk domain ini",
		"mail.cf.step1.a":       "Buka halaman pembuatan token API Cloudflare:",
		"mail.cf.step2":         "Pilih Create Token, lalu template Edit zone DNS.",
		"mail.cf.step3":         "Di Zone Resources, pilih zona %s. Izin yang diperlukan: Zone · DNS · Edit dan Zone · Zone · Read.",
		"mail.cf.step4":         "Buat token lalu tempel di bawah. Hapus token di Cloudflare setelah digunakan.",
		"mail.cf.token":         "Token API",
		"mail.cf.token.hint":    "Hanya digunakan untuk operasi ini dan tidak pernah disimpan di server.",
		"mail.cf.add":           "Tambahkan record",
		"mail.cf.zone":          "Zona: %s",
		"mail.cf.st.added":      "Ditambahkan",
		"mail.cf.st.exists":     "Sudah ada",
		"mail.cf.st.conflict":   "Bertentangan dengan record yang ada",
		"mail.cf.st.failed":     "Gagal",
		"mail.cf.nohostip":      "IP publik tidak terdeteksi; record A untuk %s tidak ditambahkan. Tambahkan secara manual.",
		"mail.cf.conflict":      "Ada record yang bentrok. Panel tidak menimpa atau menghapusnya. Tinjau dan ubah secara manual di Cloudflare.",
		"mail.cf.err.token":     "Token API tidak valid. Gunakan 20–128 huruf, angka, garis bawah, atau tanda hubung.",
		"mail.cf.err.nodomain":  "Domain ini belum ditambahkan ke server email.",
		"mail.cf.err.badtoken":  "Cloudflare menolak token API ini. Periksa token.",
		"mail.cf.err.noperm":    "Izin token tidak cukup. Berikan Zone · DNS · Edit dan Zone · Zone · Read untuk zona yang benar.",
		"mail.cf.err.nozone":    "Token tidak dapat mengakses zona untuk domain ini. Pilih zona yang benar saat membuat token.",
		"mail.cf.err.ratelimit": "Batas laju Cloudflare tercapai. Coba lagi dalam semenit.",
		"mail.cf.err.network":   "Tidak dapat terhubung ke Cloudflare dari server ini.",
		"mail.cf.err.off":       "Aktifkan server email terlebih dahulu.",
	} {
		id[k] = v
	}
}
