package web

func init() {
	for k, v := range map[string]string{
		"kind.go":           "Go / biner Linux",
		"new.desc.go":       "Jalankan aplikasi HTTP Go atau biner Linux lain sebagai layanan situs web.",
		"new.go.entry":      "Jalur berkas yang dapat dijalankan di dalam akar situs. Aplikasi mendengarkan di 127.0.0.1 pada port dari variabel PORT.",
		"go.run.hint":       "Unggah berkas melalui pengelola berkas, beri akun situs izin eksekusi, lalu terapkan konfigurasi untuk memulai layanan.",
		"page.benix":        "Benix",
		"benix.intro":       "Pasang Benix %s dari GitHub. Situs dan API memakai satu domain.",
		"benix.deploy":      "Terapkan Benix",
		"benix.apply":       "Terapkan dan mulai ulang",
		"benix.empty":       "Belum ada situs Benix yang dikonfigurasi.",
		"benix.dns":         "Arahkan domain ke server ini dan terbitkan sertifikat dari tab SSL situs.",
		"benix.benchmark":   "Tolok ukur VPS",
		"benix.local":       "Ukur CPU, memori, dan disk VPS ini. Hasil tersimpan dalam sesi ini selama 30 menit kecuali diterbitkan.",
		"benix.running":     "Tolok ukur sedang berjalan. Halaman diperbarui otomatis.",
		"benix.disk":        "Kinerja disk",
		"benix.average":     "Rata-rata",
		"benix.round":       "Uji %d",
		"benix.seq.write":   "Tulis sekuensial",
		"benix.seq.read":    "Baca sekuensial",
		"benix.latency":     "Latensi",
		"benix.block":       "Ukuran blok",
		"benix.read.iops":   "IOPS baca",
		"benix.write.iops":  "IOPS tulis",
		"benix.read.bw":     "Laju baca",
		"benix.write.bw":    "Laju tulis",
		"benix.network":     "Kecepatan jaringan",
		"benix.endpoint":    "Server pengujian",
		"benix.download":    "Unduh",
		"benix.upload":      "Unggah",
		"benix.run":         "Jalankan tolok ukur",
		"benix.metric":      "Metrik",
		"benix.value":       "Hasil",
		"benix.public":      "Lihat laporan publik",
		"benix.publish":     "Terbitkan hasil",
		"benix.needs.https": "Terapkan Benix dan aktifkan HTTPS untuk menerbitkan hasil ini.",
		"benix.expired":     "Hasil kedaluwarsa, sudah diganti, atau sedang diterbitkan.",
	} {
		id[k] = v
	}
}
