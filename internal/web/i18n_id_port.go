package web

// English text of the service ports card on the firewall page.
func init() {
	for k, v := range map[string]string{
		"port.title":           "Port layanan",
		"port.sub":             "Pindahkan SSH, panel, phpMyAdmin, atau webmail ke port lain. Firewall dan fail2ban mengikuti perubahan ini.",
		"port.col.svc":         "Layanan",
		"port.col.now":         "Port saat ini",
		"port.col.new":         "Port baru",
		"port.svc.ssh":         "SSH",
		"port.svc.panel":       "Panel",
		"port.svc.pma":         "phpMyAdmin",
		"port.svc.webmail":     "Webmail",
		"port.none":            "Tidak terpasang",
		"port.pma.none":        "Pasang phpMyAdmin di halaman Layanan terlebih dahulu.",
		"port.webmail.none":    "Tersedia setelah panel terpasang.",
		"port.webmail.off":     "(digunakan saat webmail diaktifkan)",
		"port.busy":            "Selesaikan perubahan di atas terlebih dahulu.",
		"port.change":          "Ubah",
		"port.cancel":          "Batal, pertahankan port lama",
		"port.open":            "Buka panel di port %d",
		"port.wait.ssh":        "SSH kini mendengarkan di %s dan juga %s.",
		"port.wait.ssh.d":      "Buka sesi SSH baru di port %s. Jika berhasil, tutup port lama. Sesi yang sedang terbuka tetap terbuka. Jika tidak ada tindakan, hanya port lama yang dipulihkan setelah 10 menit.",
		"port.finish.ssh":      "Berhasil, tutup %s",
		"port.wait.panel":      "Panel kini merespons di port %d dan juga %d.",
		"port.wait.panel.go":   "Buka panel di port baru dan selesaikan perubahan di sana. Browser akan memperingatkan soal sertifikat sekali lagi jika sertifikatnya self-signed. Jika tidak ada tindakan, hanya port lama yang dipulihkan setelah 10 menit.",
		"port.wait.panel.here": "Anda membuka halaman ini di port baru, jadi port tersebut berfungsi. Tutup port lama untuk menyelesaikan.",
		"port.finish.panel":    "Tutup port %d",
		"port.hint.two":        "SSH dan panel berubah dalam dua langkah: port baru dibuka berdampingan dengan port lama, dan port lama baru ditutup setelah Anda memastikan port baru berfungsi.",
		"port.hint.provider":   "Jika penyedia Anda memiliki firewall sendiri (security group), buka port baru di sana terlebih dahulu. Panel tidak dapat mengubahnya.",
		"port.hint.detect":     "Port SSH dideteksi dari sshd, termasuk jika penyedia menggunakan port selain 22. Terminal dan pengelola file selalu menggunakan port yang terdeteksi.",
		"port.fail":            "Port tidak diubah",
		"port.err.bad":         "Port tidak valid: %s.",
		"port.err.svc":         "Layanan tidak dikenal.",
		"port.err.waiting":     "Perubahan port lain belum selesai. Selesaikan atau batalkan terlebih dahulu.",
		"act.port.set":         "Ubah port %s menjadi %d",
		"act.port.finish":      "Selesaikan perubahan port %s",
		"act.port.cancel":      "Batalkan perubahan port %s",
	} {
		id[k] = v
	}
}
