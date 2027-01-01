<p align="center"><img src="../logo.svg" alt="Mini Panel" width="72"></p>

<h1 align="center">Mini Panel</h1>

<p align="center">
Küçük VPS'ler için Go ile yazılmış hafif bir barındırma kontrol paneli. Tek ikili dosya, 1 vCPU / 256 MiB RAM üzerinde iyi çalışır.<br>
<a href="https://mpanel.biz">mpanel.biz</a> · <a href="https://mpanel.biz/install/">Kurulum</a> · <a href="https://github.com/marixdev/mini-panel/releases">Sürümler</a> · <a href="https://demo.mpanel.biz">Demo</a> · <a href="https://t.me/minipanelbiz">Telegram</a>
</p>

<p align="center"><a href="../README.md">English</a> · <a href="README.vi.md">Tiếng Việt</a> · <a href="README.zh.md">简体中文</a> · <a href="README.ja.md">日本語</a> · <a href="README.ko.md">한국어</a> · <a href="README.de.md">Deutsch</a> · <a href="README.fr.md">Français</a> · <a href="README.es.md">Español</a> · <a href="README.pt.md">Português (Brasil)</a> · <a href="README.id.md">Bahasa Indonesia</a> · <a href="README.ru.md">Русский</a> · <b>Türkçe</b> · <a href="README.th.md">ไทย</a> · <a href="README.fil.md">Filipino</a></p>

---

## Kurulum

VPS'e root olarak giriş yapın ve şunu çalıştırın:

```sh
curl -fsSL https://mpanel.biz/install.sh | sh
```

Kurulum programı SHA256SUMS minisign imzasını ve sağlama toplamını doğrular. PHP, Node.js ve veritabanları isteğe bağlıdır.

Tüm ailelerde Nginx 1.30.9. Debian/Ubuntu, EL ve tam bellek profilindeki (nominal 512 MiB ve üzeri) Alpine amd64/arm64'te PageSpeed; ModSecurity isteğe bağlı. SELinux enforcing bırakılmalı.

Bittiğinde yazdırılan kurulum bağlantısını (`https://<IP>:2610/setup?t=…`) açarak yönetici hesabını oluşturun. Bağlantı tek kullanımlık bir anahtar içerir ve hesap oluşana kadar çalışır. `mpn web setup-link` komutu bağlantıyı yeniden yazdırır.

Seçenekler: `MPN_VERSION=1.0.2` belirli bir sürümü kurar, `MPN_PANEL_PORT=2610` panel portunu değiştirir.

**İşletim sistemleri:** Ubuntu 22.04, 24.04, 26.04, Debian 12, 13 ve AlmaLinux, Rocky Linux, CentOS Stream 9, 10; x86_64 veya arm64 (aarch64) mimarisinde. RHEL ailesinde SELinux açık kalır ve firewalld kapatılır (panel güvenlik duvarını nftables ile yönetir).


## 1.5.0 desteği ve sınırları

- En az 256 MiB RAM; 512 MiB önerilir. 256 MiB'de statik site, ters proxy, PHP ve SQLite CLI vardır; veritabanı yönetimi, ağır hizmetler ve arka plan uygulamaları gizlenir. 128 MiB resmen desteklenmez.
- Alpine Linux 3.25 (amd64/arm64) OpenRC ve yerel musl paketlerini kullanır. HTTPS paneli 2610'a sabit; web yayını (80/443) varsayılan olarak açık, SSH/SFTP ayrı. Alpine'da MySQL yok; tam profilde MariaDB, PostgreSQL ve Valkey (Redis protokolü) var.
- systemd RAM algılama düzeltildi: işlem başına sınırlar artık özellikleri yanlışlıkla gizlemiyor.
- Tüm ailelerde Nginx 1.30.9. Debian/Ubuntu, EL ve tam bellek profilindeki (nominal 512 MiB ve üzeri) Alpine amd64/arm64'te PageSpeed; ModSecurity isteğe bağlı. SELinux enforcing bırakılmalı.
- PHP 5.6, 7.0–7.4, 8.0–8.5 ve Node.js 18/20/22/24/26; eski sürümler yalnız uyumluluk için. Site Genel Bakış → PHP uzantıları: site bazında aç/kapat; uyumlu ionCube hazırlanır ve etkinleştirilene kadar kapalıdır. Yerleşik veya kullanılamayan modüller değiştirilemez.
- SQLite isteğe bağlı, daemon yok. Hizmetler'den kurun; tam profilde Site → Veritabanları, web kökü dışındaki özel dosyaları oluşturur, siler ve yönetir. Satır/tablo düzenleme, JSON, CSV ve SQL literal INSERT içe/dışa aktarma (100 satır / 64 KiB, sayfalı dışa aktarma). Serbest SQL veya tam dump yok; tam kurtarma için imzalı yedek kullanın.
- Hesap ayarları: yalnız girişte TOTP veya seçilen hassas işlemleri koruma, sonradan değişebilir. Devredilen roller site yeniden oluşturulunca geçerli olmaz. Ham nginx yapılandırması yalnız global yöneticiye açık; DB tarayıcı biletleri kapsamlı ve süreli.
- Yedekler WAL ile tutarlı SQLite anlık görüntüleri içerir; mevcut ID üzerine yazılmaz. Alpine DNS Agent ayrı OpenRC hizmetidir; yetkili DNS TCP ve UDP 53 gerektirir.

- Alpine 3.25: curl yoksa `apk add curl` çalıştırın. Siteler varsayılan olarak IPv4 ve IPv6 (80/443) üzerinden herkese açıktır; sağlayıcı güvenlik duvarında bu portları açın. Panel portu 2610 sabittir. Güncellemeden önce yedek alın; ikili dosya geri dönüşü tüm verileri geri yüklemez. Alpine, güncelleme sayfasından veya `mpn uninstall` ile Mini Panel'i kaldırmayı ve önceden site yedeği almayı destekler. Kaldırmadan önce e-posta ve DNS verilerini ayrı dışa aktarın.
- Systemd arka plan hizmetleri, ham vHost ve systemd günlük talimatları Debian/Ubuntu ve EL içindir, Alpine için değildir. Alpine'da mevcut site günlüklerini kullanın. Ham vHost'u yalnızca genel yöneticiler düzenleyebilir.
- Alpine tam bellek profili (nominal 512 MiB veya üzeri), Nginx veya Apache hibrit üzerinde yerel ya da kaynaktan derlenmiş PHP ile WordPress yöneticisini ve tek tıklamalı PHP uygulamalarını destekler (minimum: WordPress ≥7.4; Laravel/Yii ≥8.2; CodeIgniter/CakePHP ≥8.2; phpBB ≥7.2). PHP 8.1/8.2 gerektiğinde doğrulanmış intl modülünü kullanır. Composer için 1 GiB önerilir. Eski PHP sadece uyumluluk içindir; güvenlik denetimleri atlanmaz. SSH/SFTP site bazında açılır.

[ionCube](https://github.com/marixdev/mini-panel/blob/main/docs/ioncube-compatibility.md)


## Özellikler

- **Web siteleri:** PHP 5.6 ve 7.0'dan 8.5'e (site başına bir PHP-FPM havuzu), Node.js 18'den 24'e, Python, statik siteler ve ters proxy'ler. Her sitenin kendi sistem hesabı, alan adı, SSH/SFTP, dosya yöneticisi, web terminali, cron, günlükleri ve düzenlenebilir bir vHost'u vardır (yüklenmeden önce `nginx -t` ile denetlenir).
- **Uygulama kurucu:** WordPress, Laravel, CodeIgniter 4, CakePHP, Yii 2 ve bir WordPress yöneticisi (güncellemeler, eklentiler, temalar).
- **SSL:** Önce DNS denetimi ve otomatik yenilemeyle Let's Encrypt, özel sertifikalar, CSR üretimi. Panelin kendi sertifikası da vardır.
- **Veritabanları:** MariaDB veya MySQL, veritabanı başına bir kullanıcı, geçici bir hesapla oturum açan phpMyAdmin.
- **E-posta** (varsayılan olarak kapalı): Postfix, Dovecot, OpenDKIM. Alan adları, posta kutuları ve takma adlar her web sitesinin içinden yönetilir. Cloudflare'e doğrudan eklenebilen hazır MX/SPF/DKIM/DMARC kayıtları vardır. [mpn-mail](https://github.com/marixdev/mpn-mail) web postası kimse kullanmadığında kapanır.

  **Website → Email** bölümünü açın. Yeni posta kutusu formu, değiştirebileceğiniz oluşturulmuş bir parolayla açılır. Aynı anda 50'ye kadar posta kutusu oluşturmak için UTF-8 CSV, Excel `.xlsx` çalışma kitabı veya UTF-8 TXT dosyası yükleyin (en fazla 256 KiB). CSV dosyası ve Excel'deki ilk çalışma sayfası sırasıyla `address,password,quota_mb` kullanır. TXT dosyasında her satırda bir adres bulunur. Web sitesinin posta alan adı için tam adresleri veya `support` gibi yerel adları kullanın. Parolayı otomatik oluşturmak için boş bırakın. Sayfadan ayrılmadan önce oluşturulan parolaları sonuç ekranından kopyalayın.
- **Yedeklemeler:** her gece alınır, 7 tanesi saklanır, arayüzden geri yüklenir, rclone ile Google Drive, S3 (Cloudflare R2, AWS, Wasabi), Backblaze B2, SFTP, WebDAV veya FTP'ye sunucu dışına kopyalanır. Her MANIFEST dosyası makinenin kendi anahtarıyla imzalanır.
- **Güvenlik:** SSH'yi veya panel portunu kilitleyemeyen bir nftables güvenlik duvarı, OWASP CRS'li ModSecurity, fail2ban, iki adımlı doğrulama (TOTP) ve Cloudflare arkasındaki ziyaretçilerin gerçek adresleri.
- **İzleme:** 24 saat boyunca CPU, bellek, yük, ağ, disk ve servis durumu.
- **Güncellemeler:** ana menüdeki **Update** bölümünden veya `mpn update -apply` ile. Bir sürüm yalnızca imzası programa gömülü anahtarla eşleşirse kurulur.
- **Arayüz** 14 dilde (İngilizce, Vietnamca, Basitleştirilmiş Çince, Japonca, Korece, Almanca, Fransızca, İspanyolca, Brezilya Portekizcesi, Endonezyaca, Rusça, Türkçe, Tayca, Filipince), açık ve koyu tema seçenekleriyle.

## Nasıl çalışır

- `mpn web`, arayüzü root yetkisi olmayan bir kullanıcı olarak sunar. systemd'nin tuttuğu ve yalnızca nginx ile phpMyAdmin'in açabildiği `/run/mpn-web/web.sock` Unix soketini dinler ve TLS ile çalışan nginx'in arkasında yer alır.
- Node.js ve Python uygulamaları, yalnızca nginx'in erişebildiği kendi Unix soketlerini (`/run/mpn-app/<site>/app.sock`, yolu `SOCKET` ve `PORT` içinde) dinler. RHEL ailesinde `127.0.0.1` üzerindeki bir portu dinlerler.
- `mpn root`, root olarak çalışan bir yardımcıdır. Bir Unix soketini dinler ve yalnızca sabit bir işlem listesini kabul eder. Her değer, komut satırı argümanı olmadan önce yeniden denetlenir ve hiçbir kabuk devreye girmez.
- Parolalar, özel anahtarlar ve sertifikalar standart girdi üzerinden iletilir; argümanlarda, günlüklerde veya veritabanında asla yer almaz.
- Makinedeki her değişiklik bir adım planıdır. Varsayılan olarak yalnızca gösterilir, `-apply` ile çalıştırılır. `nginx -t` veya bir adım başarısız olursa eski dosyalar geri yüklenir.
- nginx her işletim sisteminde 1.30.9 sürümüne sabitlenir (nginx.org'dan alınır, `apt-mark hold` veya `dnf versionlock` ile tutulur). Böylece `apt upgrade` veya `dnf upgrade` bu sürüm için derlenmiş modülleri bozmaz ([mpn-packages](https://github.com/marixdev/mpn-packages)). Her indirme, kaynak kodda yazılı bir SHA-256 ile karşılaştırılır. Node.js sürümlerinin ayrıca bir Node.js sürümleyicisinin geçerli imzasını taşıması gerekir.
- Panelin verileri SQLite'ta tutulur: `/var/lib/mpn/mpn.db`, izin modu 0600.

## Eşlik eden depolar

Panel bu bileşenleri sürümlerinden indirir ve kaynak kodda sabitlenmiş SHA-256 değerini denetler:

| Depo | Panelin kullanım amacı | Sabitlendiği yer |
|---|---|---|
| [marixdev/mpn-mail](https://github.com/marixdev/mpn-mail) | `/webmail/` adresinde web postası (özelleştirilmiş bir lilmail) | `internal/mail/webmail.go` |
| [marixdev/mpn-packages](https://github.com/marixdev/mpn-packages) | nginx 1.30.9 için derlenmiş PageSpeed ve ModSecurity modülleri; PHP 5.6 ile 7.0-7.3 ve AlmaLinux, Rocky Linux, CentOS Stream için OWASP CRS | `internal/installer/nginx.go`, `internal/installer/el.go` |

## Komut satırı

```
mpn version | update | tune | plan | site | db | backup | cron | firewall | security | panel | cloud | app | wp | mail | services | root | web
```

Bir alt komuttan sonra bayrakları görmek için `-h` ekleyin. Makineyi değiştiren komutlar, `-apply` verilmedikçe yalnızca ne yapacaklarını gösterir. Parolayı unuttuysanız: `mpn web passwd`. Kimlik doğrulayıcı uygulamasını kaybettiyseniz: `mpn web 2fa-off`.

| Ne | Nerede |
|---|---|
| İkili dosya | `/usr/local/bin/mpn` ve `/usr/local/bin/mpn-cloud` (rclone içeren aynı program, sunucu dışı kopyalar için) |
| Panel veritabanı | `/var/lib/mpn/mpn.db` |
| Her sitenin sertifikaları | `/etc/mpn/certs/<site>/` |
| Her sitenin nginx günlükleri | `/var/log/mpn/sites/<site>/` |
| Yedeklemeler | `/var/backups/mpn/<site>/<time>/` |
| Yedekleme imza anahtarı | `/etc/mpn/backup.key` |
| Servisler | `mpn-root`, `mpn-web.socket`, `mpn-web`, `mpn-renew.timer`, `mpn-backup.timer` |

## Kaynak koddan derleme

Go 1.27 veya daha yenisi gerekir:

```sh
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -o mpn ./cmd/mpn
```

Testleri `go test ./...` ile çalıştırın. CI, her push'ta gofmt, vet, testleri ve govulncheck'i çalıştırır ([ci.yml](../.github/workflows/ci.yml)). Sürümler, bir `v*` etiketi gönderildiğinde GitHub Actions tarafından derlenir ve imzalanır ([release.yml](../.github/workflows/release.yml)). Sürüm notları, o sürümün [CHANGELOG.md](../CHANGELOG.md) içindeki bölümünden alınır. `internal/web` içindeki şablonları düzenledikten sonra CSS'i Tailwind v4 ile yeniden derleyin: `tailwindcss -i assets/input.css -o assets/app.css --minify`. CodeMirror düzenleyicisi `tools/editor` içinde derlenir.

## Lisans

Mini Panel, [GNU General Public License v3.0](../LICENSE) altında yayımlanmıştır. Üçüncü taraf kütüphaneler ve lisansları [NOTICE](../NOTICE) dosyasında listelenmiştir.
