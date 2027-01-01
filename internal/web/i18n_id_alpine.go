package web

func init() {
	for k, v := range map[string]string{
		"alpine.site.local":          "HTTP situs hanya dapat diakses dari server ini (loopback).",
		"alpine.ssh.local":           "SSH/SFTP hanya dapat diakses dari server ini. Untuk akses berkas jarak jauh, gunakan Pengelola Berkas atau Terminal di panel.",
		"alpine.backup.note":         "Cadangan lokal harian tersedia pada profil RAM minimal 512 MiB; profil yang lebih kecil menggunakan cadangan manual. Pemulihan menimpa berkas dan tabel yang diarsipkan, tetapi mempertahankan berkas baru yang tidak terkait.",
		"alpine.ssl.local":           "Hanya sertifikat khusus yang tersedia. HTTPS hanya dapat diakses dari server ini; penerbitan dan perpanjangan otomatis tidak tersedia.",
		"alpine.website.unsupported": "Jenis situs, versi PHP, atau aplikasi yang dipilih tidak didukung. Aplikasi PHP di Alpine memerlukan PHP 8.3–8.5 native.",
		"alpine.webmail.local":       "Webmail hanya mendengarkan di antarmuka lokal. Gunakan terowongan SSH atau nonaktifkan lalu aktifkan kembali dengan akses publik.",
		"alpine.webmail.public":      "Izinkan akses jarak jauh ke Webmail (port HTTPS harus diizinkan oleh firewall server dan penyedia)",
		"alpine.runtime.title":       "Lingkungan runtime aplikasi",
	} {
		id[k] = v
	}
}
