package web

func init() {
	for k, v := range map[string]string{
		"kind.go":      "Go / biner Linux",
		"new.desc.go":  "Jalankan aplikasi HTTP Go atau biner Linux lain sebagai layanan situs web.",
		"new.go.entry": "Jalur berkas yang dapat dijalankan di dalam akar situs. Aplikasi mendengarkan di 127.0.0.1 pada port dari variabel PORT.",
		"go.run.hint":  "Unggah berkas melalui pengelola berkas, beri akun situs izin eksekusi, lalu terapkan konfigurasi untuk memulai layanan.",
		"page.benix":   "Benix",
		"benix.intro":  "Pasang Benix %s dari GitHub. Situs dan API memakai satu domain.",
		"benix.deploy": "Terapkan Benix",
		"benix.apply":  "Terapkan dan mulai ulang",
		"benix.empty":  "Belum ada situs Benix yang dikonfigurasi.",
		"benix.dns":    "Arahkan domain ke server ini dan terbitkan sertifikat dari tab SSL situs.",
	} {
		id[k] = v
	}
}
