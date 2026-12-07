package web

// English text of the certificate card of the security page: the certificate of the panel and of the database browser, which share one.
func init() {
	for k, v := range map[string]string{
		"psl.title":            "Sertifikat SSL panel",
		"psl.sub":              "Panel dan phpMyAdmin memakai satu sertifikat, sehingga peringatan browser di kedua port hilang saat diakses lewat domain.",
		"psl.mode.selfsigned":  "Ditandatangani sendiri",
		"psl.mode.letsencrypt": "Let's Encrypt",
		"psl.mode.custom":      "Sertifikat khusus",
		"psl.selfsigned.d":     "Panel memakai sertifikat yang ditandatangani sendiri sehingga browser menampilkan peringatan. Arahkan sebuah domain ke server ini dan terbitkan sertifikat di bawah.",
		"psl.domain":           "Domain",
		"psl.urls":             "Alamat akses",
		"psl.panel":            "Panel",
		"psl.pma":              "phpMyAdmin",
		"psl.notcover":         "Sertifikat saat ini tidak mencakup domain ini.",
		"psl.auto":             "Let's Encrypt, diperbarui otomatis 30 hari sebelum kedaluwarsa menggunakan timer pembaruan situs web.",
		"psl.manual":           "Sertifikat khusus tidak diperbarui otomatis. Ganti sebelum kedaluwarsa.",
		"psl.le.title":         "Terbitkan dengan Let's Encrypt",
		"psl.le.desc":          "Gratis. Panel memeriksa DNS, membuka server block nginx di port 80 untuk verifikasi, dan memasang sertifikat untuk kedua port.",
		"psl.le.btn":           "Terbitkan sertifikat",
		"psl.le.replace":       "Terbitkan ulang",
		"psl.le.hint":          "Arahkan A record domain ke %s dan buka port 80 ke Internet, termasuk di firewall penyedia Anda. Gunakan domain terpisah untuk panel.",
		"psl.own.title":        "Gunakan sertifikat khusus",
		"psl.own.desc":         "Tempel sertifikat yang dibeli atau diterbitkan pihak lain yang mencakup domain di atas.",
		"psl.own.btn":          "Pasang sertifikat",
		"psl.relogin":          "Setelah mengubah, buka panel dengan domain baru dan masuk lagi. Sesi terikat pada alamat aslinya.",
		"psl.off.title":        "Kembali ke sertifikat yang ditandatangani sendiri",
		"psl.off.warn":         "Panel tidak akan merespons lagi di domain ini. Akses tetap tersedia melalui IP dengan sertifikat self-signed.",
		"psl.off.btn":          "Gunakan sertifikat self-signed",
		"psl.fail":             "Tindakan tidak berhasil",
		"psl.err.domain":       "Masukkan domain huruf kecil yang mengandung titik, mis. panel.example.com. Alamat IP tidak didukung.",
		"psl.err.nokey":        "Tempel kunci privat sertifikat.",
		"psl.err.site":         "Domain ini milik sebuah situs web. Gunakan nama terpisah untuk panel, mis. panel.example.com.",
		"psl.err.dns":          "Domain tidak mengarah ke server ini. Periksa record A lalu coba lagi dalam beberapa menit.",
		"act.psl.le":           "Terbitkan sertifikat Let's Encrypt untuk panel",
		"act.psl.custom":       "Pasang sertifikat kustom untuk panel",
		"act.psl.off":          "Pulihkan sertifikat self-signed panel",
	} {
		id[k] = v
	}
}
