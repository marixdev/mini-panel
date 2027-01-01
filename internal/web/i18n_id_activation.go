package web

func init() {
	for k, v := range map[string]string{
		"page.activation":         "Aktifkan Mini Panel",
		"activation.description":  "Tautkan VPS ini dengan akun Mini Panel Community Anda.",
		"activation.active":       "Diaktifkan",
		"activation.servers":      "Server saya",
		"activation.instructions": "Salin kode, konfirmasikan di akun Community, lalu periksa aktivasi.",
		"activation.link":         "Buka aktivasi Community",
		"activation.poll":         "Periksa aktivasi",
		"activation.privacy":      "Hanya sistem operasi dan pengenal IP server yang dilindungi yang digunakan. Kata sandi lokal atau data situs web tidak dikirim.",
		"activation.begin":        "Mulai aktivasi gratis",
		"activation.unavailable":  "Aktivasi sementara tidak tersedia. Coba lagi.",
		"activation.expired":      "Kode aktivasi kedaluwarsa. Mulai lagi.",
	} {
		id[k] = v
	}
}
