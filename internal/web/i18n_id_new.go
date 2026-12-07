package web

// English text of the "add a website" flow.
func init() {
	for k, v := range map[string]string{
		"page.sitenew":     "Tambah situs web",
		"sites.new":        "Tambah situs web",
		"new.title":        "Tambah situs web",
		"new.sub":          "Pilih jenis situs web yang akan dibuat.",
		"new.back":         "Kembali",
		"new.create":       "Buat situs web",
		"new.desc.php":     "Situs web PHP seperti WordPress atau Laravel. Setiap situs web memiliki pool proses PHP sendiri.",
		"new.desc.python":  "Aplikasi Python (Flask, Django, FastAPI…) yang berjalan sebagai layanan di virtual environment sendiri, dengan nginx meneruskan permintaan ke aplikasi tersebut.",
		"new.desc.node":    "Aplikasi Node.js yang berjalan sebagai layanan khusus, dengan nginx meneruskan permintaan ke aplikasi tersebut.",
		"new.desc.static":  "Sajikan file HTML, CSS, dan gambar yang sudah ada.",
		"new.desc.proxy":   "Teruskan semua permintaan ke alamat lain, seperti aplikasi di server lain.",
		"f.hosts.hint":     "Satu domain, misalnya example.com. Atur www nanti di Ringkasan dan terbitkan sertifikat di tab SSL.",
		"f.user":           "Akun situs web",
		"f.user.hint":      "Akun SSH/SFTP utama untuk situs web ini. Diisi dari domain; Anda dapat mengubahnya.",
		"f.password":       "Kata sandi akun",
		"f.password.hint":  "Digunakan untuk SSH/SFTP. Setelah dibuat, kata sandi hanya muncul sekali di halaman hasil: simpan kata sandi tersebut.",
		"f.password.gen":   "Buat kata sandi baru",
		"f.password.empty": "Kosongkan untuk dibuat otomatis",
		"res.access":       "Login SSH/SFTP\n  server:   %s\n  username: %s\n  password: %s",
		"err.password":     "Kata sandi tidak valid: gunakan 12–64 karakter tanpa spasi, tanda kutip, garis miring terbalik, atau backtick.",
		"err.sitename":     "Tidak dapat menentukan nama situs web dari domain. Periksa domain.",
		"err.kind":         "Jenis situs web tidak valid.",
		"err.nohosts":      "Masukkan setidaknya satu domain.",
		"err.userreserved": "Nama akun %q dicadangkan oleh sistem. Pilih nama lain.",
		"err.userexists":   "Akun %q sudah ada di server ini. Pilih nama lain.",
		"err.userused":     "Akun %q sudah digunakan oleh situs web %q. Pilih nama lain.",
		"err.siteused":     "Situs web bernama %q sudah ada.",
		"err.phpmissing":   "PHP %q belum terpasang. Pasang dengan: mpn plan -php <version> -apply",
		"err.nodemissing":  "Node.js %q belum terpasang. Pasang dengan: mpn plan -node <version> -apply",
		"new.nophp":        "Tidak ada versi PHP yang terpasang. Pasang dengan: mpn plan -php 8.4 -apply",
		"new.nonode":       "Tidak ada versi Node.js yang terpasang. Pasang dengan: mpn plan -node 22 -apply",
		"err.exitstatus":   "Perintah gagal. Lihat detail hasil di bawah.",
	} {
		id[k] = v
	}
}
