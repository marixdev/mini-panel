package web

func init() {
	for k, v := range map[string]string{
		"kind.change":      "Ubah jenis situs",
		"kind.target":      "Jenis situs baru",
		"kind.configure":   "Konfigurasi",
		"kind.change.hint": "Siapkan berkas aplikasi terlebih dahulu. Deployment otomatis dijeda saat beralih dari tipe statis.",
		"kind.change.port": "Kosongkan untuk memakai soket bawaan atau port yang ditetapkan otomatis.",

		"kind.go":      "Go / biner Linux",
		"new.desc.go":  "Jalankan aplikasi HTTP Go atau biner Linux lain sebagai layanan situs web.",
		"new.go.entry": "Jalur berkas yang dapat dijalankan di dalam akar situs. Aplikasi mendengarkan di 127.0.0.1 pada port dari variabel PORT.",
		"go.run.hint":  "Unggah berkas melalui pengelola berkas, beri akun situs izin eksekusi, lalu terapkan konfigurasi untuk memulai layanan.",
	} {
		id[k] = v
	}
}
