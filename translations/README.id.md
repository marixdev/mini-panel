<p align="center"><img src="../logo.svg" alt="Mini Panel" width="72"></p>

<h1 align="center">Mini Panel</h1>

<p align="center">
Panel kontrol hosting yang ringan untuk VPS kecil, ditulis dengan Go. Satu binary, berjalan baik di 1 vCPU / 256 MiB RAM.<br>
<a href="https://mpanel.biz">mpanel.biz</a> · <a href="https://mpanel.biz/install/">Pasang</a> · <a href="https://github.com/marixdev/mini-panel/releases">Rilis</a> · <a href="https://demo.mpanel.biz">Demo</a> · <a href="https://t.me/minipanelbiz">Telegram</a>
</p>

<p align="center"><a href="../README.md">English</a> · <a href="README.vi.md">Tiếng Việt</a> · <a href="README.zh.md">简体中文</a> · <a href="README.ja.md">日本語</a> · <a href="README.ko.md">한국어</a> · <a href="README.de.md">Deutsch</a> · <a href="README.fr.md">Français</a> · <a href="README.es.md">Español</a> · <a href="README.pt.md">Português (Brasil)</a> · <b>Bahasa Indonesia</b> · <a href="README.ru.md">Русский</a> · <a href="README.tr.md">Türkçe</a> · <a href="README.th.md">ไทย</a> · <a href="README.fil.md">Filipino</a></p>

---

## Pemasangan

Masuk ke VPS sebagai root lalu jalankan:

```sh
curl -fsSL https://mpanel.biz/install.sh | sh
```

Installer memverifikasi tanda tangan minisign SHA256SUMS dan checksum program. PHP, Node.js dan database opsional.

Nginx 1.30.9 di semua keluarga. PageSpeed pada Debian/Ubuntu, EL, dan Alpine amd64/arm64 dengan profil memori lengkap (nominal 512 MiB atau lebih); ModSecurity opsional. Pertahankan SELinux enforcing.

Setelah selesai, buka tautan pengaturan yang ditampilkan (`https://<IP>:2610/setup?t=…`) untuk membuat akun administrator. Tautan ini membawa kunci sekali pakai dan tetap berlaku sampai akun dibuat. `mpn web setup-link` menampilkan tautan tersebut lagi.

Opsi: `MPN_VERSION=1.0.2` memasang versi tertentu, `MPN_PANEL_PORT=2610` mengubah port panel.

**Sistem operasi:** Ubuntu 22.04, 24.04, 26.04, Debian 12, 13, dan AlmaLinux, Rocky Linux, CentOS Stream 9, 10, pada x86_64 atau arm64 (aarch64). Pada keluarga RHEL, SELinux tetap aktif dan firewalld dimatikan (panel mengelola firewall dengan nftables).


## Dukungan dan batasan 1.5.0

- RAM minimal 256 MiB; 512 MiB disarankan. Pada 256 MiB: situs statis, reverse proxy, PHP dan CLI SQLite; pengelolaan basis data, layanan berat serta aplikasi latar disembunyikan. 128 MiB tidak didukung resmi.
- Alpine Linux 3.25 (amd64/arm64) memakai OpenRC dan paket musl asli. HTTPS panel tetap di 2610; publikasi web (80/443) aktif secara bawaan, SSH/SFTP terpisah. MySQL tidak tersedia di Alpine; MariaDB, PostgreSQL dan Valkey (protokol Redis) tersedia pada profil lengkap.
- Perbaikan deteksi RAM systemd: batas memori proses tidak lagi menyembunyikan fitur secara keliru.
- Nginx 1.30.9 di semua keluarga. PageSpeed pada Debian/Ubuntu, EL, dan Alpine amd64/arm64 dengan profil memori lengkap (nominal 512 MiB atau lebih); ModSecurity opsional. Pertahankan SELinux enforcing.
- PHP 5.6, 7.0–7.4, 8.0–8.5 dan Node.js 18/20/22/24/26; versi lama hanya untuk kompatibilitas. Ikhtisar situs → ekstensi PHP: sakelar per situs; ionCube disiapkan bila kompatibel dan nonaktif hingga diaktifkan. Modul bawaan atau tidak tersedia tidak dapat diubah.
- SQLite opsional tanpa daemon. Pasang di Services; pada profil lengkap, Situs → Database membuat, menghapus dan mengelola berkas privat di luar web root. Edit baris/tabel dan impor/ekspor JSON, CSV, SQL INSERT literal (100 baris / 64 KiB per impor, ekspor per halaman). Tanpa SQL bebas atau dump penuh; gunakan cadangan bertanda tangan untuk pemulihan penuh.
- Pengaturan akun: TOTP hanya login atau tindakan sensitif yang dipilih, dapat diubah. Peran delegasi tidak berlaku kembali saat situs dibuat ulang. Konfigurasi nginx mentah hanya untuk admin global; tiket browser basis data terbatas dan kedaluwarsa.
- Cadangan mencakup snapshot SQLite konsisten dengan WAL; pemulihan tidak menimpa ID yang ada. Di Alpine, DNS Agent memakai OpenRC terpisah; DNS otoritatif perlu TCP dan UDP 53.

- Alpine 3.25: jalankan `apk add curl` jika belum ada curl. Situs tersedia secara publik melalui IPv4 dan IPv6 (80/443) secara bawaan; izinkan port tersebut di firewall penyedia. Port panel tetap 2610. Cadangkan sebelum memperbarui; rollback biner bukan pemulihan semua data. Alpine mendukung penghapusan Mini Panel melalui halaman pembaruan atau `mpn uninstall` dengan opsi mencadangkan situs terlebih dahulu. Ekspor email dan DNS secara terpisah sebelum menghapus.
- Layanan latar belakang systemd, vHost mentah, dan petunjuk log systemd berlaku untuk Debian/Ubuntu dan EL, bukan Alpine. Gunakan log situs yang tersedia di Alpine. Hanya administrator global yang boleh mengedit vHost mentah.
- Profil penuh Alpine (nominal 512 MiB atau lebih) mendukung pengelola WordPress dan aplikasi PHP sekali klik dengan Nginx atau Apache hybrid, PHP native atau hasil kompilasi sesuai versi minimum (WordPress ≥7.4; Laravel/Yii ≥8.2; CodeIgniter/CakePHP ≥8.2; phpBB ≥7.2). PHP 8.1/8.2 memakai modul intl terverifikasi bila diperlukan. Disarankan 1 GiB untuk Composer. PHP lama hanya untuk kompatibilitas; pemeriksaan keamanan dependensi tidak dilewati. SSH/SFTP diaktifkan per situs.

[ionCube](https://github.com/marixdev/mini-panel/blob/main/docs/ioncube-compatibility.md)


## Fitur

- **Situs web:** PHP 5.6 dan 7.0 sampai 8.5 (satu pool PHP-FPM per situs), Node.js 18 sampai 24, Python, situs statis, dan reverse proxy. Setiap situs punya akun sistem, domain, SSH/SFTP, pengelola file, terminal web, cron, log, dan vHost yang bisa diedit (diperiksa dengan `nginx -t` sebelum dimuat).
- **Pemasang aplikasi:** WordPress, Laravel, CodeIgniter 4, CakePHP, Yii 2, serta pengelola WordPress (pembaruan, plugin, tema).
- **SSL:** Let's Encrypt dengan pemeriksaan DNS terlebih dahulu dan pembaruan otomatis, sertifikat kustom, pembuatan CSR. Panel juga memiliki sertifikatnya sendiri.
- **Database:** MariaDB atau MySQL, satu pengguna per database, phpMyAdmin yang masuk dengan akun sementara.
- **Email** (nonaktif secara default): Postfix, Dovecot, OpenDKIM. Domain, kotak surat, dan alias dikelola di dalam setiap situs web, dengan rekaman MX/SPF/DKIM/DMARC siap pakai yang bisa langsung ditambahkan ke Cloudflare. Web mail [mpn-mail](https://github.com/marixdev/mpn-mail) berhenti berjalan saat tidak ada yang memakainya.

  Buka **Website → Email**. Formulir kotak surat baru dimulai dengan kata sandi yang dibuat otomatis, dan Anda bisa menggantinya. Untuk membuat hingga 50 kotak surat sekaligus, unggah CSV UTF-8, buku kerja Excel `.xlsx`, atau file TXT UTF-8 (maksimal 256 KiB). CSV dan worksheet pertama di Excel memakai urutan `address,password,quota_mb`. TXT memakai satu alamat per baris. Gunakan alamat lengkap untuk domain surat situs web tersebut, atau nama lokal seperti `support`. Kosongkan kolom kata sandi untuk membuatnya otomatis. Salin kata sandi yang dibuat dari hasil sebelum meninggalkan halaman.
- **Backup:** setiap malam, 7 salinan disimpan, pemulihan dari antarmuka, salinan off-site lewat rclone ke Google Drive, S3 (Cloudflare R2, AWS, Wasabi), Backblaze B2, SFTP, WebDAV, atau FTP. Setiap MANIFEST ditandatangani dengan kunci milik mesin itu sendiri.
- **Keamanan:** firewall nftables yang tidak bisa mengunci SSH atau port panel, ModSecurity dengan OWASP CRS, fail2ban, login dua faktor (TOTP), serta alamat asli pengunjung di balik Cloudflare.
- **Monitoring:** CPU, memori, load, jaringan, disk, dan status layanan selama 24 jam.
- **Pembaruan:** dari **Update** di menu utama atau `mpn update -apply`. Rilis hanya dipasang jika tanda tangannya cocok dengan kunci yang ditanamkan di dalam program.
- **Antarmuka** dalam 14 bahasa (Inggris, Vietnam, Tionghoa Sederhana, Jepang, Korea, Jerman, Prancis, Spanyol, Portugis Brasil, Indonesia, Rusia, Turki, Thai, Filipino), mode terang dan gelap.

## Cara kerja

- `mpn web` menyajikan antarmuka sebagai pengguna tanpa hak root. Program ini mendengarkan di Unix socket `/run/mpn-web/web.sock`, yang dijaga systemd dan hanya boleh dibuka oleh nginx dan phpMyAdmin. Di depannya ada nginx dengan TLS.
- Aplikasi Node.js dan Python mendengarkan di Unix socket sendiri (`/run/mpn-app/<site>/app.sock`, path-nya ada di `SOCKET` dan `PORT`) yang hanya bisa dijangkau oleh nginx. Pada keluarga RHEL, aplikasi mendengarkan di port pada `127.0.0.1`.
- `mpn root` adalah helper yang berjalan sebagai root. Program ini mendengarkan di Unix socket dan hanya menerima daftar operasi yang tetap. Setiap nilai diperiksa ulang sebelum dijadikan argumen baris perintah, dan tidak ada shell yang terlibat.
- Kata sandi, kunci privat, dan sertifikat dikirim lewat standard input, tidak pernah lewat argumen, log, atau database.
- Setiap perubahan pada mesin berupa rencana langkah. Secara default rencana hanya ditampilkan, dan baru dijalankan dengan `-apply`. Jika `nginx -t` atau salah satu langkah gagal, file lama dikembalikan.
- nginx dikunci di 1.30.9 pada setiap sistem operasi (diunduh dari nginx.org, ditahan dengan `apt-mark hold` atau `dnf versionlock`), sehingga `apt upgrade` atau `dnf upgrade` tidak merusak modul yang dibangun untuk versi itu ([mpn-packages](https://github.com/marixdev/mpn-packages)). Setiap unduhan dibandingkan dengan SHA-256 yang tertulis di sumber, dan rilis Node.js juga harus memiliki tanda tangan valid dari perilis Node.js.
- Data panel berada di SQLite, `/var/lib/mpn/mpn.db`, mode 0600.

## Repositori pendamping

Panel mengunduh komponen-komponen ini dari rilisnya dan memeriksa SHA-256 yang ditetapkan di sumber:

| Repositori | Dipakai panel untuk | Ditetapkan di |
|---|---|---|
| [marixdev/mpn-mail](https://github.com/marixdev/mpn-mail) | Web mail di `/webmail/` (lilmail yang sudah disesuaikan) | `internal/mail/webmail.go` |
| [marixdev/mpn-packages](https://github.com/marixdev/mpn-packages) | Modul PageSpeed dan ModSecurity yang dibangun untuk nginx 1.30.9; PHP 5.6 dan 7.0 sampai 7.3 serta OWASP CRS untuk AlmaLinux, Rocky Linux, CentOS Stream | `internal/installer/nginx.go`, `internal/installer/el.go` |

## Baris perintah

```
mpn version | update | tune | plan | site | db | backup | cron | firewall | security | panel | cloud | app | wp | mail | services | root | web
```

Tambahkan `-h` setelah subperintah untuk melihat flag-nya. Perintah yang mengubah mesin hanya menampilkan apa yang akan dilakukan kecuali diberi `-apply`. Lupa kata sandi: `mpn web passwd`. Kehilangan aplikasi autentikator: `mpn web 2fa-off`.

| Apa | Lokasi |
|---|---|
| Binary | `/usr/local/bin/mpn`, dan `/usr/local/bin/mpn-cloud` (program yang sama dengan rclone, untuk salinan off-site) |
| Database panel | `/var/lib/mpn/mpn.db` |
| Sertifikat tiap situs | `/etc/mpn/certs/<site>/` |
| Log nginx tiap situs | `/var/log/mpn/sites/<site>/` |
| Backup | `/var/backups/mpn/<site>/<time>/` |
| Kunci penandatangan backup | `/etc/mpn/backup.key` |
| Layanan | `mpn-root`, `mpn-web.socket`, `mpn-web`, `mpn-renew.timer`, `mpn-backup.timer` |

## Membangun dari sumber

Memerlukan Go 1.27 atau yang lebih baru:

```sh
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -o mpn ./cmd/mpn
```

Jalankan tes dengan `go test ./...`. CI menjalankan gofmt, vet, tes, dan govulncheck pada setiap push ([ci.yml](../.github/workflows/ci.yml)). Rilis dibangun dan ditandatangani oleh GitHub Actions saat tag `v*` didorong ([release.yml](../.github/workflows/release.yml)); catatan rilis diambil dari bagian versi tersebut di [CHANGELOG.md](../CHANGELOG.md). Setelah mengubah template di `internal/web`, bangun ulang CSS dengan Tailwind v4: `tailwindcss -i assets/input.css -o assets/app.css --minify`. Editor CodeMirror dibangun di `tools/editor`.

## Lisensi

Mini Panel dirilis di bawah [GNU General Public License v3.0](../LICENSE). Pustaka pihak ketiga dan lisensinya tercantum di [NOTICE](../NOTICE).
