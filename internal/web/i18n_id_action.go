package web

func init() {
	for k, v := range map[string]string{
		"action.group.site_extensions": "Ubah ekstensi PHP",
		"page.action2fa":               "Konfirmasi tindakan",
		"action.title":                 "Perlindungan tindakan",
		"action.scope":                 "Cakupan perlindungan",
		"action.login":                 "Hanya masuk",
		"action.advanced":              "Masuk dan tindakan terpilih",
		"action.choose":                "Tindakan yang dilindungi",
		"action.scopehint":             "Pilih operasi yang memerlukan kode baru. Izin yang ada tetap berlaku.",
		"action.fresh":                 "Gunakan kode baru. Kode yang sudah digunakan tidak dapat digunakan ulang.",
		"action.save":                  "Simpan perlindungan",
		"action.saved":                 "Perlindungan tindakan disimpan",
		"action.invalid":               "Pilih cakupan yang valid dan minimal satu tindakan.",
		"action.expired":               "Konfirmasi kedaluwarsa atau tidak valid. Mulai ulang tindakan.",
		"action.locked":                "Terlalu banyak percobaan atau tindakan tertunda. Coba lagi nanti.",
		"action.wrong":                 "Kode salah atau telah digunakan. Tunggu kode berikutnya.",
		"action.confirmhint":           "Periksa operasi sebelum memasukkan kode. Konfirmasi kedaluwarsa dalam dua menit.",
		"action.confirm":               "Verifikasi dan lanjutkan",
		"action.group.site_create":     "Buat situs web",
		"action.group.site_delete":     "Hapus situs web",
		"action.group.site_kind":       "Ubah jenis situs web",
		"action.group.db_delete":       "Hapus basis data",
		"action.group.db_password":     "Ubah kata sandi basis data",
		"action.group.backup_restore":  "Pulihkan cadangan",
		"action.group.vhost":           "Edit konfigurasi Nginx",
		"action.group.terminal":        "Buka Terminal",
		"action.group.ssh":             "Kelola akses SSH/SFTP",
		"action.group.users":           "Kelola akun dan izin",
		"action.group.password":        "Ubah kata sandi akun",
		"action.group.security":        "Ubah pengaturan keamanan",
		"action.group.services":        "Kelola layanan",
		"action.group.update":          "Perbarui Mini Panel",
		"action.group.uninstall":       "Copot Mini Panel",
	} {
		id[k] = v
	}
}
