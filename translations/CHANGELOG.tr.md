# Değişiklik Günlüğü

Mini Panel'deki tüm önemli değişiklikler burada kaydedilir. Sürüm numaraları [Semantic Versioning](https://semver.org/) kurallarını izler.

Çeviri kaynağı [CHANGELOG.md](../CHANGELOG.md) (İngilizce). Diğer diller: [English](../CHANGELOG.md) · [Tiếng Việt](CHANGELOG.vi.md) · [简体中文](CHANGELOG.zh.md) · [日本語](CHANGELOG.ja.md) · [한국어](CHANGELOG.ko.md) · [Deutsch](CHANGELOG.de.md) · [Français](CHANGELOG.fr.md) · [Español](CHANGELOG.es.md) · [Português (Brasil)](CHANGELOG.pt.md) · [Bahasa Indonesia](CHANGELOG.id.md) · [Русский](CHANGELOG.ru.md) · **Türkçe** · [ไทย](CHANGELOG.th.md) · [Filipino](CHANGELOG.fil.md)

## [Unreleased]

## [1.5.0] - 2027-01-01

- En az 256 MiB RAM; 512 MiB önerilir. 256 MiB'de statik site, ters proxy, PHP ve SQLite CLI vardır; veritabanı yönetimi, ağır hizmetler ve arka plan uygulamaları gizlenir. 128 MiB resmen desteklenmez.
- Alpine Linux 3.25 (amd64/arm64) OpenRC ve yerel musl paketlerini kullanır. HTTPS paneli 2610'a sabit; web yayını (80/443) varsayılan olarak açık, SSH/SFTP ayrı. Alpine'da MySQL yok; tam profilde MariaDB, PostgreSQL ve Valkey (Redis protokolü) var.
- systemd RAM algılama düzeltildi: işlem başına sınırlar artık özellikleri yanlışlıkla gizlemiyor.
- Tüm ailelerde Nginx 1.30.9. Debian/Ubuntu, EL ve tam bellek profilindeki (nominal 512 MiB ve üzeri) Alpine amd64/arm64'te PageSpeed; OWASP CRS ile ModSecurity üç sistem ailesinde de var; Alpine tam bellek profilinde etkinleştirilince otomatik kurulur. SELinux enforcing bırakılmalı.
- PHP 5.6, 7.0–7.4, 8.0–8.5 ve Node.js 18/20/22/24/26; eski sürümler yalnız uyumluluk için. Site Genel Bakış → PHP uzantıları: site bazında aç/kapat; uyumlu ionCube hazırlanır ve etkinleştirilene kadar kapalıdır. Yerleşik veya kullanılamayan modüller değiştirilemez.
- SQLite isteğe bağlı, daemon yok. Hizmetler'den kurun; tam profilde Site → Veritabanları, web kökü dışındaki özel dosyaları oluşturur, siler ve yönetir. Satır/tablo düzenleme, JSON, CSV ve SQL literal INSERT içe/dışa aktarma (100 satır / 64 KiB, sayfalı dışa aktarma). Serbest SQL veya tam dump yok; tam kurtarma için imzalı yedek kullanın.
- Hesap ayarları: yalnız girişte TOTP veya seçilen hassas işlemleri koruma, sonradan değişebilir. Devredilen roller site yeniden oluşturulunca geçerli olmaz. Ham nginx yapılandırması yalnız global yöneticiye açık; DB tarayıcı biletleri kapsamlı ve süreli.
- Yedekler WAL ile tutarlı SQLite anlık görüntüleri içerir; mevcut ID üzerine yazılmaz. Alpine DNS Agent ayrı OpenRC hizmetidir; yetkili DNS TCP ve UDP 53 gerektirir.

- Alpine 3.25: curl yoksa `apk add curl` çalıştırın. Siteler varsayılan olarak IPv4 ve IPv6 (80/443) üzerinden herkese açıktır; sağlayıcı güvenlik duvarında bu portları açın. Panel portu 2610 sabittir. Güncellemeden önce yedek alın; ikili dosya geri dönüşü tüm verileri geri yüklemez. Alpine, güncelleme sayfasından veya `mpn uninstall` ile Mini Panel'i kaldırmayı ve önceden site yedeği almayı destekler. Kaldırmadan önce e-posta ve DNS verilerini ayrı dışa aktarın.
- Systemd arka plan hizmetleri, ham vHost ve systemd günlük talimatları Debian/Ubuntu ve EL içindir, Alpine için değildir. Alpine'da mevcut site günlüklerini kullanın. Ham vHost'u yalnızca genel yöneticiler düzenleyebilir.
- Alpine tam bellek profili (nominal 512 MiB veya üzeri), Nginx veya Apache hibrit üzerinde yerel ya da kaynaktan derlenmiş PHP ile WordPress yöneticisini ve tek tıklamalı PHP uygulamalarını destekler (minimum: WordPress ≥7.4; Laravel/Yii ≥8.2; CodeIgniter/CakePHP ≥8.2; phpBB ≥7.2). PHP 8.1/8.2 gerektiğinde doğrulanmış intl modülünü kullanır. Composer için 1 GiB önerilir. Eski PHP sadece uyumluluk içindir; güvenlik denetimleri atlanmaz. SSH/SFTP site bazında açılır.

[ionCube](https://github.com/marixdev/mini-panel/blob/main/docs/ioncube-compatibility.md)

## [1.4.1] - 2026-12-27

- AlmaLinux, Rocky Linux, CentOS Stream ve RHEL üzerinde otomatik BIND9 kurulumu ve birincil Yerel DNS desteği eklendi. Hizmet yerel RPM paketleri ve SELinux etiketlerini kullanır; mevcut Debian ve Ubuntu yapılandırmaları korunur.
- DNS Agent kaydından sonra da dâhil olmak üzere kısıtlayıcı umask kullanıldığında BIND bölge dosyası izinleri düzeltildi.

## [1.4.0] - 2026-12-23

### Eklenenler

- BIND9 ile birincil ve ikincil bölgeleri destekleyen isteğe bağlı yetkili DNS eklendi. DNS menüsünde Cloudflare ve Yerel DNS ayrı sekmelerde tutulur. Bağımsız DNS Agent, web paneli olmadan Debian ve RHEL ailesi ikincil sunucularını destekler.
- Panel üzerinden SSH ile ikincil DNS Agent kurulumu ve kaydı; sunucu parmak izi onayı ve canlı ilerleme takibi. Yetkili SOA seri numaraları karşılaştırılarak eşitleme kontrol edilir.
- Mobil cihazlarda Yerel DNS bölge listeleri ve kayıt yönetimi iyileştirildi.

## [1.3.9] - 2026-12-20

### Eklenenler

- Yöneticiler, Genel Bakış üzerinden mevcut bir web sitesini desteklenen herhangi bir türe dönüştürebilir. Mini Panel site hesabını ve verilerini korur, dönüştürme başarısız olursa önceki yapılandırmayı geri yükler.

## [1.3.8] - 2026-12-14

### Eklenenler

- systemd hizmeti ve nginx ters proxy kullanan Go / Linux ikili dosya web sitesi türü eklendi.

### Güvenlik

- Go ve çalışma zamanı bağımlılıkları güvenlik yamaları içeren sürümlere güncellendi.

## [1.3.7] - 2026-12-12

- Cloudflare DNS kurulumu ve web sitesi hız testi, panelin desteklediği tüm dillere çevrildi.

## [1.3.6] - 2026-12-11

### Eklendi

- Web sitesi Terminali'ne kayıtlı komutlar ve yalnızca yöneticilerin görebildiği komut geçmişi eklendi. Geçmiş en fazla 72 saat saklanır.
- Panelde ve Telegram üzerinden ortak Cloudflare DNS yönetimi, alan adı kayıt sorgulama ve alan adı süre sonu uyarıları.
- Sunucu ölçümleri, isteğe bağlı CheckHost ve Google PageSpeed Insights ile CSV ve HTML dışa aktarımı sunan Website Speed Test.

### Düzeltildi

- Sıfır dahil tüm Lighthouse puanları doğru gösteriliyor; hız testi ve komut geçmişi sayfaları Mini Panel arayüzüyle uyumlu hâle getirildi.

## [1.3.5] - 2026-12-10

### Eklendi

- Duyarlı gezinme, sabit üst bilgi ve alt bilgi, klavye kısayolları ile hizmet ve dağıtım logolarına sahip V2 panel arayüzü.
- Üst bilgideki bildirim menüsü son Etkinlik kayıtlarını gösteriyor.
- Cloudflare Tunnel ve ters proxy'ler için panel ana bilgisayar adları, sertifika kurulumundan bağımsız olarak ayarlanabiliyor.
- Panel sertifikaları Cloudflare DNS-01 ile verilip yenilenebiliyor; güvenilen Cloudflare ve loopback bağlantıları için ziyaretçi IP adreslerini geri yükleme seçeneği de var.

### Düzeltildi

- Cloudflare Origin CA ve özel CA zincirleri için özel sertifika seçeneği daha anlaşılır hâle getirildi.
- Web sitesi yönetimi ve veritabanı kurulumu denetimleri mobilde erişilebilir kalıyor.

## [1.3.4] - 2026-12-08

### Düzeltildi

- nginx, ana makine adı veya www takma adı için otomatik e-posta yapılandırma yolunu yüklediğinde HTTPS sertifikası kurulumunun başarısız olması düzeltildi.
- Oluşturulan nginx yapılandırmasında HTTP/2 her sunucu bloğunda ayrı ayrı etkinleştiriliyor ve TLS dinleme seçenekleri tutarlı hâle getiriliyor.

## [1.3.3] - 2026-12-07

### Eklendi

- Mini Panel ve Webmail'de 14 arayüz dili sunuldu.
- Android'deki MPN Mail için bir HTTPS keşif uç noktası eklendi ve Webmail bölümünden en son Android APK'sına bağlantı verildi.

### Güncellendi

- Webmail 1.0.6, altı ek arayüz diliyle birlikte paketlendi.

### Değiştirildi

- Email sayfası, MPN Mail for Android'e Webmail'in üstünde kendi bölümünü veriyor; indirme düğmesi, telefonlar için QR kodu ve kurulum adımları bu bölümde yer alıyor.
- README ve bu değişiklik günlüğü 14 arayüz dilinin tamamında mevcut. Çeviriler `translations/` klasöründe.
- Update sayfası sürüm notlarını panelin diliyle gösterir; çeviri yoksa İngilizceye döner.

## [1.3.2] - 2026-12-07

### Düzeltildi

- Mobil Webmail yazma ekranındaki tepkisiz denetimler ve düzensiz dokunma alanları düzeltildi, dil seçici yenilendi.
- Posta DNS yönergeleri, gönderen alan adının SPF kaydına sunucunun tek genel IPv4 adresini ekler ve ayrı bir SMTP HELO adı için SPF kaydı sağlar.
- Webmail, gönderimden sonra yazma penceresini kapatır, gönderim başarısız olursa taslağı saklar ve Sent ile diğer klasörleri kendi URL'lerinde açar.

### Eklendi

- Webmail'de yenilenmiş bir oturum açma sayfası, gelen kutusu ve yazma penceresi var.
- Webmail oturum açma ekranından veya posta kutusundan Vietnamca, İngilizce veya Basitleştirilmiş Çince seçilebilir.
- Webmail oturum açma sayfasının altbilgisinde Mini Panel telif hakkı bildirimi görünür.

## [1.3.1] - 2026-12-06

### Eklendi

- Debian ve Ubuntu üzerindeki statik HTTPS siteleri için Deployment sekmesi. CI'dan, site başına bir belirteçle doğrulanmış ZIP yükleyin, canlı derlemeleri atomik olarak değiştirin ve önceki derlemeye geri dönün.
- Web sitesi hesabına ait mevcut Node.js süreçlerini bulmak ve yönetmek için PM2 sekmesi.
- Apache hibrit sitelerde site bazlı webmail'i etkinleştirme düzeltildi; yalnızca Nginx yeniden yüklenir.
- Posta kutusu oluşturma ekranı güçlü bir parola önerir. CSV, Excel XLSX veya düz metin adres listelerinden seferde en fazla 50 posta kutusu içe aktarılabilir.
- Mobil posta kutusu oluşturma düzeni düzeltildi ve kota etiketindeki yinelenen MB birimi kaldırıldı.
- Static Deployment EL9 ve EL10'u da destekler. Yükleme, HTTPS teslimi, geri alma ve hizmet yeniden başlatma, SELinux Enforcing etkinken AlmaLinux 9 ve 10 üzerinde doğrulandı.

## [1.3.0] - 2026-12-06

### Düzeltildi

- Nginx işçisi panel durum dizinine geçemediğinde Let's Encrypt HTTP-01 isteğinin 403 döndürmesi düzeltildi. Bu düzeltme Nginx ve Apache hibrit web sitelerini kapsar ve etkilenen kurulumları bir sonraki sertifika isteğinde veya yenilemede onarır.

## [1.2.9] - 2026-12-06

### Eklendi

- **30 günlük sunucu izleme geçmişi.** İzleme grafikleri artık 1 saat, 6 saat, 24 saat, 7 gün ve 30 gün seçeneklerini sunar. Örnekler 30 saniyede bir toplanır; son 24 saat tam ayrıntıyla saklanır, daha eski geçmiş ise disk kullanımını sınırlamak için 5 dakikalık ortalamalar olarak tutulur.

### Değiştirildi

- **Çince karşılama sayfası.** Yeniden tasarlanan karşılama sayfası artık Basitleştirilmiş Çince'yi destekler; tarayıcı dili algılama ve dil değiştirici dahil.

- **Yeni karşılama sayfası.** Her yeni web sitesi, Vietnamca ve İngilizce yeniden tasarlanmış bir karşılama sayfası alır. Bu sayfa, onu sunan dosyayı, çalışma zamanı sürümünü ve bu web sitesi türü için sonraki adımları gösterir.
- **Node.js ve Python web siteleri karşılama sayfalarını gerçek kod olarak alır.** Başlangıç dosyası artık tek satıra sıkıştırılmış bir HTML sayfası yerine, içinde sayfa bulunan okunabilir bir `.js`/`.cjs`/`.mjs` (`.mjs` için ES modülü) veya `.py` sunucusudur. Bu değişiklik, eski Node.js sayfasında görünen `{{FILE}}` yazısını da düzeltir.

### Düzeltildi

- **Eski işlemcili Ubuntu 26.04 kurulumu.** nginx.org, Ubuntu 26.04 nginx'ini x86-64-v3 için derler; bu nedenle AVX2 desteği olmayan bir işlemciye sahip VPS'te kurulum `nginx: CPU ISA level is lower than required` hatasıyla duruyordu. Bu tür işlemcilerde kurucu artık aynı nginx 1.30.7 sürümünün Ubuntu 24.04 derlemesini kullanır; bu derleme her x86-64 işlemcide çalışır ve aynı PageSpeed ve ModSecurity modüllerini yükler.

## [1.2.8] - 2026-12-06

### Eklendi

- **PHP web siteleri için Apache hibrit modu.** PHP web sunucusunu her web sitesinin ayarlarından seçin. Apache, sınırlı bir `.htaccess` kuralı kümesini destekler ve her site için kendi PHP-FPM soketi ve özel ağ ad alanıyla çalışır. Genel istekleri, TLS'yi ve ACME'yi hâlâ Nginx yönetir. Apache hibrit modu Debian/Ubuntu ve EL9/EL10'u destekler; SELinux Enforcing, AlmaLinux 9 ve 10 üzerinde doğrulandı.
- **Services'te Apache durumu.** Her Apache web sitesinin arka uç ve ön soket durumunu görün ve listeden ayarlarını açın.

### Düzeltildi

- Web sitesi genel görünümü Apache için doğru PHP-FPM soketini denetler ve Apache hizmetinin ile ön soketinin durumunu bildirir.
- Arka uç geçişleri, Apache ile nginx arasında geçiş yaparken izinlerin doğru kalması için ayrı PHP-FPM soketleri kullanır. Yedeklemeler, sitenin Apache gerektirdiğini kaydeder.

## [1.2.7] - 2026-12-05

### Eklendi

- **Kötü amaçlı yazılım taraması (YARA).** Security sayfasındaki yeni bölüm, her web sitesinin PHP ve JavaScript dosyalarında web kabuğu ve arka kapı izlerini tarar (çözülmüş yüklerin eval'i, istekten alınan komutlar, bilinen web kabukları, Node.js'te kabuklar ve madenciler). Etkinleştirildiğinde `yara` kurar, her gece en düşük öncelikle tarar (bir çekirdeğin dörtte biri, boşta disk), `node_modules`, `vendor` ve 2 MB'ı aşan dosyaları atlar ve yalnızca yeni veya değişmiş dosyaları yeniden okur. Yalnızca bildirir: hiçbir şey silinmez veya değiştirilmez ve bir bulgu kenara ayrılabilir. `mpn scan status|enable|disable|run|ignore` aynı işlemleri SSH üzerinden yapar.
- **PostgreSQL.** Services sayfası, seçtiğiniz ana sürüm için PostgreSQL'i PGDG depolarından MariaDB veya MySQL'in yanına kurar. Yeni bir veritabanı hangi sunucuda bulunduğunu belirtir; bu sonradan değiştirilemez. Sunucu yalnızca loopback adreslerini dinler ve SCRAM parolalarını kabul eder. Yedeklemeler PostgreSQL veritabanlarını `pg_dump` ve `psql` ile dökür ve geri yükler.
- **PostgreSQL için Adminer.** Bir web sitesinin Databases sekmesindeki Adminer düğmesi, yalnızca o veritabanı için geçici bir rolle oturum açılmış Adminer 6.3.2'yi açar; bu rol 30 dakika sonra veya oturum kapatıldığında sona erer. Adminer'in kendi oturum açma formu kapalıdır. Adminer, phpMyAdmin'in de kullandığı Mini Panel temasını kullanır (phpMyAdmin'e de açık/koyu geçiş eklenmiştir), Mini Panel işaretiyle ve açık/koyu geçişle birlikte.
- **Harbor temalı phpMyAdmin.** phpMyAdmin, panel için hazırlanmış yeni bir görünüme sahip (Harbor: turuncu vurgulu mavi ve mürekkep rengi, koyu yan ağaç, düz tablolar ve formlar, Lucide simgeleri, panelin kendisi tarafından sunulan Geist yazı tipi) ve sağ üstte tarayıcıda seçimi hatırlayan bir açık/koyu geçişi var. phpMyAdmin'in kaldır düğmesi yoktur: veritabanı sunucusuyla birlikte gider. Panel zaten güncelse `mpn panel migrate` temayı yeniden yazar. Mevcut sunucularda `mpn panel migrate` komutu bunu kurar.
- **Web sitesi başına Redis ve Memcached.** Services sayfası programları kurar; her web sitesi kendi sunucusunu Overview sekmesinden açar. Bu sunucu, web sitesinin hesabı altında, yalnızca o sitenin açabildiği bir soket üzerinde ve seçtiğiniz bellekle (16 ila 2048 MB) çalışır. Bellek, arka plan hizmetlerinin payına dahil edilir.
- **Kaldırma.** Settings ve `mpn uninstall -mode backup|all` paneli ve kurduğu her şeyi kaldırır. Backup modunda her web sitesi önce `/root/mpn-backups-<time>` içine yedeklenir; başarısız bir yedekleme, hiçbir şey silinmeden kaldırmayı durdurur.

### Değiştirildi

- PHP 7.3 ve daha eski sürümler, MySQL 8 yüklü bir makinede kurulabilir. Kurulum, MySQL'in eski parola eklentisini etkinleştirir (`99-mpn_legacy.cnf` içinde) ve MySQL'i yeniden başlatır; MySQL bununla başlamazsa dosya kaldırılır ve MySQL yeniden başlatılır. Bundan önce oluşturulmuş veritabanı kullanıcıları daha güçlü girişi korur: Databases sekmesinde (veya `mpn db passwd` ile) parolalarını yeniden belirleyin; bu da onları eski eklentiye taşır. Services sayfası bunu PHP sürümlerinin üstünde belirtir.
- Tabletten itibaren ana menü, sağ kenarın dışına taşan bağlantıları gizlemek yerine ikinci bir satıra geçer.
- Tabletten itibaren altbilgi, sayfa kaydırılırken ekranın altında kalır; üstbilgi de üstte kalır. Yeni sürüm bildirimi onun üstünde görünür.

## [1.2.6] - 2026-12-01

### Eklendi

- **Tarayıcı üzerinden depolama oturumu.** Dropbox, OneDrive, Box, pCloud, Google Drive (rclone belirteci) ve tarayıcıdan oturum açan diğer depolar artık kendi bilgisayarınızda `rclone authorize` gerektirmez. Backups sekmesi bir oturum açma bağlantısı gösterir; erişime izin verdikten sonra depolamanın verdiği adresi (veya kodu) yapıştırın, panel bağlanıp sınar. "Use your own app" seçeneği, tüm rclone kullanıcılarının paylaştığı uygulama yerine kendi istemci kimliğinizi ve sırrınızı kullanır. `rclone authorize` ile üretilmiş bir belirteç yine yapıştırılabilir. Yarım kalmış bir oturum açma iptal edilebilir ve kendiliğinden sona erer.
- **Bu sunucuda tutulan yedeklemeler.** Depolama alanına dış kopyalama açıkken Backups sekmesinde ikinci bir sayı görünür: *Kept on this server*, 0 ile depolamada tutulan sayı arasında. Bu sayının üstündeki yedeklemeler, depolamadaki her kopyası tamamen doğrulandıktan sonra sunucudan silinir; doğrulanamayan yedek kalır. Sayıyı kaydetmek hemen bir kopyalama başlatır, böylece eski yedekler bir sonraki geceyi beklemeden birkaç dakika içinde gider. `mpn backup local -site NAME -n 2 -apply` aynı işlemi SSH üzerinden yapar.
- **Arka plan hizmetlerinin bellek payı.** Tüm web sitelerinin tüm arka plan hizmetleri birlikte sunucu belleğinin en fazla %40'ını kullanabilir (`mpn bg limit -percent 10..90` bunu değiştirir); böylece veritabanı ve web siteleri geri kalanı kullanır. Kendi sınırı olmayan bir hizmet bu payın dörtte birini alır ve Background sekmesi bunu "(default)" olarak gösterir.

### Değiştirildi

- `mpanel.biz/install.sh` kurucusu, `SHA256SUMS` dosyasına yalnızca minisign imzası sürüm anahtarıyla, `openssl` kullanılarak ve hiçbir şey indirilmeden doğrulandıktan sonra güvenir. İmza eksik veya yanlışsa kurulum durur ve hiçbir şey kurulmaz; yalnızca sağlama toplamına geri dönüş yoktur.
- Backups sekmesi iki sayıyı, alanı ve Save düğmesini sağda olan satırlar olarak gösterir.

### Yükseltme notları

- Mevcut arka plan hizmetleri, yeniden yazılana kadar birim dosyalarını korur. Güncellemeden sonra bir kez `mpn bg sync -all` çalıştırın (veya Background sekmesinde bir hizmeti değiştirin); böylece sınırı olmayanlar yukarıdaki payın varsayılanını alır.

## [1.2.5] - 2026-11-27

### Eklendi

- **Site kullanıcıları.** Yönetici, yalnızca seçilen web sitelerine erişen ve her biri bir role sahip hesaplar oluşturabilir: *view* bir web sitesinin sayfalarını, dosyalarını, yedeklerini ve etkinliğini görür; *manage* ayrıca dosyaları, veritabanlarını, cron işlerini, arka plan hizmetlerini, WordPress'i ve e-postayı değiştirir; *full* ayrıca SSL'yi, vhost'u, SSH'yi ve terminali değiştirir ve yedekleri geri yükler. Users and access (`/users`) bu hesapları oluşturur, web sitelerini ve rollerini ayarlar, parola sıfırlar, devre dışı bırakır, siler veya 2FA'yı kapatır. Bir kullanıcının kullanamadığı sayfalar ve düğmeler gizlenir; panel yine de isteği reddeder. Bir site kullanıcısının kendi 2FA'sı vardır ve parolasını Settings içinde kendisi değiştirir; sunucu ayarları yöneticiye aittir. phpMyAdmin, yalnızca yönetici izin verdiğinde ve kullanıcı veritabanının sahibi olan web sitesini yönetebiliyorsa bir site kullanıcısına açılır; zaten açık olan bir phpMyAdmin penceresi, geçici veritabanı kullanıcısının süresi dolana kadar, yani açıldıktan 30 dakika sonrasına kadar çalışmaya devam eder. Activity, bir site kullanıcısına yalnızca kendi web sitelerinin olaylarını gösterir. `mpn web user-off NAME` bir kullanıcıyı SSH üzerinden devre dışı bırakır.
- **Arka plan hizmetleri.** PHP, Node.js veya Python web sitesi, sitenin hesabı altında systemd hizmetleri olarak, bir kuyruk işçisi veya bot gibi en fazla 10 uzun süreli komut çalıştırabilir (Background sekmesi veya `mpn bg`). Her biri açılıp kapatılabilir, yeniden başlatılabilir ve bellek sınırı verilebilir; sekme çalışıp çalışmadığını gösterir. Sitenin PHP, Node.js veya Python sürümü değiştiğinde yeniden yazılırlar ve site ile birlikte kaldırılırlar. `mpn bg sync -site NAME` (veya `-all`) her hizmeti veritabanından yeniden yazar ve artakalanları siler.
- **Kurtarma menüsü.** Bir terminalde `sudo mpn`, geri dönmek için komutları gösterir: yönetici parolasını sıfırlama, 2FA'yı kapatma, bir site kullanıcısını devre dışı bırakma, yeni bir kurulum bağlantısı oluşturma, panelin sertifikasını kapatma, bir port değişikliğini gösterme veya iptal etme, bir adresin engelini kaldırma, güvenlik duvarını kapatma ve paneli yeniden başlatma. Her biri bir şeyi değiştirmeden önce sorar ve çalıştırdığı komutu yazdırır. Bir betikte veya pipe içinde `mpn`, kullanım bilgisini daha önce olduğu gibi yazdırır.

## [1.2.4] - 2026-11-25

### Eklendi

- **Güncelleme bildirimleri.** Panel, başladıktan 30 saniye sonra ve ardından her 6 saatte bir yeni bir sürüm arar ve bulduğunu yeniden başlatmalar arasında saklar. Bir sürüm varsa Update sayfası, çalışan sürümden sonraki her sürümün değişiklik günlüğünü panelin dilinde ve kurmak için bir düğmeyle gösterir; diğer tüm sayfalar sağ alt köşede bu sayfaya götüren bir bildirim gösterir. Program sürümü çalıştırdığında bildirim kaybolur. Bildirimdeki × simgesi, bir sonraki sürüme kadar o tarayıcıda bildirimi gizler. "Check now" GitHub'a hemen sorar.
- **PHP 5.6**, henüz geçemeyen eski siteler için. Debian ve Ubuntu'da Sury'den gelir (`php5.6-*`, Sury hâlâ yamalıyor); AlmaLinux, Rocky Linux ve CentOS Stream 9 ile 10'da [mpn-packages](https://github.com/marixdev/mpn-packages/releases/tag/el-r3) üzerinden gelir ve OpenSSL 1.0.2u özel olarak bağlanmış şekilde derlenmiştir. mysqli, PDO ve eski `mysql_*` işlevleri, opcache, gd, curl, mbstring, xml ve zip içerir. PHP'nin kendisi Ocak 2019'dan beri 5.6 için güvenlik düzeltmesi yayımlamadı: yalnızca 7.4 veya daha yeni bir sürümde çalışamayan bir site için kullanın.
- **Veritabanına uzaktan erişim.** Bir veritabanına, seçilen adreslerden 3306 portu üzerinden erişilebilir (Databases › Remote access). Sunucu, yalnızca bir veritabanı izin verdiği sürece her adreste dinler; güvenlik duvarı 3306'yı yalnızca bu adreslere açar ve onlar için oluşturulan kullanıcı yalnızca o veritabanı üzerinde yetkiye sahiptir. Parolayı değiştirmek her adres için değiştirir. `mpn db remote` aynı işlemi SSH üzerinden yapar.
- **Veritabanı sunucusu ayarları.** Services › Database › Settings, `max_connections`, arabellek havuzunu, paket boyutunu, zaman aşımlarını ve birkaç başka değeri değiştirir; her biri denetlenmiş bir aralık içindedir. Sunucu yeni dosyayla yeniden başlatılır; başlamazsa önceki dosya geri konur ve sunucu onunla başlatılır.
- **Cloudflare DNS üzerinden SSL.** Cloudflare proxy'sinin arkasındaki (turuncu bulut) bir site veya henüz buraya işaret etmeyen bir ad, bir TXT kaydıyla sertifika alabilir: SSL sekmesinde Zone:Read ve DNS:Edit yetkili bir API belirteci verin. Belirteç yenilemeler için saklanır ve yalnızca root tarafından okunabilir.
- **Bu tarayıcıyı hatırla.** Oturum açma sayfası bir tarayıcıyı 30 gün boyunca oturum açık tutabilir. Oturumlar artık panelin yeniden başlatılmasından veya güncellenmesinden sonra da geçerli kalır. Settings kaç tarayıcının oturum açık olduğunu gösterir ve diğer tüm tarayıcıların oturumunu kapatır; yeni bir parola, `mpn web passwd` dahil her tarayıcının oturumunu kapatır.
- **Tutulan yedek sayısı.** Bir web sitesinin Backups sekmesi, tutulacak yedek sayısını 1 ile 365 arasında ayarlar (değiştirilene kadar 7). Gece yedeği, elle alınan yedek ve depolamaya kopyalama hepsi bu kadar yedek tutar; daha küçük bir sayı, sitenin eski yedeklerini hemen siler. `mpn backup keep -site NAME -n 3 -apply` aynı işlemi SSH üzerinden yapar.

### Düzeltildi

- Sağlayıcı bir `/swapfile` oluşturup zaten kullanan makinelerde kurulum swap adımında "fallocate failed: Text file busy" hatasıyla duruyordu. Mevcut swap artık korunur ve eksik kısım kendi dosyası olan `/swapfile-mpn` içine yazılır. fallocate olmayan bir dosya sisteminde dosya dd ile yazılır.
- "Full" modunda ve "Always use HTTPS" ile Cloudflare arkasındaki bir sitede sertifika yenilemesi başarısız oluyordu: yetkili kuruluş yönlendirmeyi https'ye takip ediyor, ancak site her yolu, doğrulama dahil, başka bir yere gönderiyordu. HTTPS sunucusu artık `/.well-known/acme-challenge/` isteğini kendisi yanıtlar ve bir istek öncesi kontrol, Let's Encrypt'in yaptığı gibi aynı ad üzerindeki yönlendirmeleri izler.
- phpBB kurucusu sonunda "The ../styles/prosilver/template directory does not exist" hatasıyla bozuluyordu: yönetici oluşturulur oluşturulmaz panel `/install/` klasörünü siliyordu, oysa kurucu hâlâ oradan çalışıyordu. Artık kurucunun bitmesini bekler.
- Dosya düzenleyicide metnin dışında Ctrl+A ve menüden kopyalama yalnızca ekrandaki satırları alıyordu. Artık tüm dosyayı alırlar.

### Yükseltme notları

- Bir sürüm için ilk arama, panel başladıktan 30 saniye sonra yapılır; o zamana kadar Update sayfası henüz bakmadığını bildirir.

## [1.2.3] - 2026-11-22

### Eklendi

- **Etkinlik günlüğü.** Yeni Activity sayfası, panel üzerinden yapılan işlemleri kaydeder: oturum açmalar, web siteleri, dosyalar, veritabanları, SSL, yedeklemeler, güvenlik duvarı ve güvenlik; zaman, adres, web sitesi ve başarılı olup olmadığıyla birlikte. Her web sitesinin kendi Activity sekmesi vardır. Web sitesi, tür, adres ve tarihlere göre filtreler; 1000 satıra kadar CSV dışa aktarımı. Kayıtlar 90 gün tutulur ve yalnızca root yardımcısı tarafından yazılır; bu yüzden panel üzerinden değiştirilemez veya silinemez. Parolalar, anahtarlar, sertifikalar, dosya içerikleri ve terminalde yazılanlar asla kaydedilmez. Bkz. [Activity log](https://mpanel.biz/activity/).
- **Telegram uyarıları.** Yeni Telegram sayfası; bir hizmet durduğunda, bir web sitesi yanıt vermediğinde, CPU, bellek veya disk bir sınırın üzerinde kaldığında, biri yeni bir adresten oturum açtığında, fail2ban bir adresi engellediğinde, bir yedekleme başarısız olduğunda, bir sertifikanın süresi dolmak üzereyken veya etkinlik günlüğünde Important olarak işaretlenmiş bir değişiklik yapıldığında mesaj gönderir. Bir panel merkez olur ve botu tutar; diğer sunucular tek kullanımlık bir kodla ona eşleşir ve her dakika bildirim gönderir; 3 dakika sessiz kalan bir sunucu bildirilir. Uyarılar kendi hizmetleri olan `mpn-notify` içinde çalışır, bu yüzden panel yeniden başlarken veya güncellenirken de sürer. Bkz. [Telegram alerts](https://mpanel.biz/notify/).
- **Hizmet portları.** Firewall sayfasındaki yeni kart SSH, paneli, phpMyAdmin'i veya web postasını başka bir porta taşır. SSH ve panel iki adımda değişir: yeni port eskisinin yanında açılır ve eski port yalnızca yeni portun çalıştığını onayladığınızda kapanır; onay verilmezse 10 dakika sonra yalnızca eski port geri yüklenir. Güvenlik duvarı kuralları ve fail2ban hapishaneleri değişikliği izler. `mpn port status|set|finish|cancel` aynı işlemi SSH üzerinden yapar. Bkz. [Firewall › Service ports](https://mpanel.biz/firewall/#service-ports).
- **phpBB.** phpBB 3.3.19, yeni bir PHP web sitesinin kodu olarak seçilebilir. Panel resmi paketi indirir, SHA-256 değerini denetler, veritabanını oluşturur ve phpBB için hazırlanmış bir nginx yapılandırması yazar (`app.php` yönlendirmeleri, PATH_INFO, dahili klasörler reddedilir). Kurulumu, sonuç sayfasında gösterilen veritabanı bilgileriyle phpBB'nin kendi kurucusunda `/install/` adresinde tamamlarsınız. Bir yönetici oluşturulduktan sonra panel `/install/` yolunu kapatır ve klasörü bir dakika içinde kaldırır.

### Düzeltildi

- Bazı sağlayıcıların ayarladığı gibi, SSH'si 22 dışında bir portta dinleyen sunucularda her web sitesinin terminali ve dosya yöneticisi çalışmıyordu. Panel her zaman `127.0.0.1:22` adresine bağlanıyordu. Artık sshd'nin hangi portta dinlediğini root yardımcısından sorar, cevabı bir dakika saklar ve bağlantı reddedildiğinde yeniden sorar; böylece sonradan değiştirilen port yeniden başlatma olmadan bulunur.
- Ubuntu 24.04 ve üzeri sürümlerde sshd, yalnızca bir bağlantı geldiğinde `ssh.socket` tarafından başlatılır. Güvenlik duvarı SSH portunu okuyamadığı için gerçek port yerine 22'yi açık bırakıyordu; bu da SSH'si 22 portunda olmayan bir sunucuda SSH erişimini kilitliyordu. Panel artık portu `ssh.socket`'ten de okur, ancak yalnızca o çalışırken: systemd kapalı bir soketin adreslerini de yazdırır, bu yüzden Debian'da değişiklikten sonra eski port (22) listede kalıp yenisinin yanında açık duruyordu.
- AlmaLinux, Rocky Linux ve CentOS Stream'de SELinux adımı, panel portu ne olursa olsun web postasının portuna 2612 etiketini veriyordu. 2610 dışında bir panel portunda nginx, web postasının portunu dinleyemiyordu. Etiket artık panel portunu izler ve web postası açıldığında portuna yeniden etiket verilir.

### Değiştirildi

- Ubuntu 26.04, diğer tüm desteklenen sistemler gibi nginx 1.30.7'yi nginx.org'dan alır; PageSpeed ve ModSecurity modülleri [mpn-packages](https://github.com/marixdev/mpn-packages/releases/tag/nginx-1.30.7-r2) üzerinden gelir. Eskiden Ubuntu'nun nginx 1.28.3 sürümünü kullanıyordu; panel bunu `apt-mark hold` ile tutuyordu. Tutulan paketler güvenlik güncellemesi almaz; bu yüzden 18 Kasım'dan önce kurulan makine CVE-2026-123007 düzeltmesi olmadan kalmıştı.

### Yükseltme notları

- Ubuntu 26.04'te `mpn update`, Ubuntu'nun nginx paketini, `nginx-module-pagespeed` (We-Amp) ve `libnginx-mod-http-modsecurity` paketlerini tek bir apt çalıştırmasında nginx.org'dan gelen 1.30.7 ve ona göre derlenmiş modüllerle değiştirir. Panelin siteleri ve `/etc/nginx` içindeki ayarları korunur. Yeni nginx `nginx -t` denetimini geçemezse eski paketler ve apt dosyaları geri konur ve güncelleme durur; değişiklikten önceki dosyalar `/var/backups/mpn-nginx-upgrade/old` içindedir.

## [1.2.2] - 2026-11-19

### Güvenlik

- nginx, 1.28.3 sürümünden 1.30.7 sürümüne yükseltildi. Bu sürüm, 18 Kasım 2026 nginx uyarılarını düzeltir; bunlar arasında CVE-2026-123007 (HTTP/2 akış denetiminde bellek bozulması, HTTP/2 kullanan her sitede oturum açmadan erişilebilir) ve CVE-2026-118899 vardır. 1.28 dalı düzeltme almayacak. PageSpeed ve ModSecurity modülleri 1.30.7 için yeniden derlendi ([nginx-1.30.7-r1](https://github.com/marixdev/mpn-packages/releases/tag/nginx-1.30.7-r1), [el-r2](https://github.com/marixdev/mpn-packages/releases/tag/el-r2)) ve daha önceki gibi SHA-256 ile doğrulanıyor.

### Düzeltildi

- Yönetici hesabının henüz oluşturulmadığı bir makinede `mpn update` önceki sürümü geri yüklüyordu; çünkü `/login`, tarayıcıyı orada `/setup` adresine yönlendiriyor ve denetim bunu panelin yanıt vermediği şeklinde yorumluyordu. Düzeltme 1.2.2 ve sonrası güncellemeler için çalışır.
- Panelin kendi yazı tipi (JetBrains Mono), her sayfada içerik güvenlik politikası tarafından reddediliyordu.

### Yükseltme notları

- `mpn update` (ve Update sayfası), önceki bir sürümle kurulmuş makinenin nginx'ini, yüklediği modüllerle birlikte 1.30.7 sürümüne taşır. Eski yapılandırma ve modüller `/var/backups/mpn-nginx-upgrade/old` içinde saklanır. Yeni nginx `nginx -t` denetimini geçemezse eski paket, modüller ve sabitleme geri konur ve güncelleme durur. Ubuntu 26.04, dağıtımın nginx sürümünü korur.

## [1.2.1] - 2026-11-18

### Düzeltildi

- Panelin sayfaları 1.2.0'da daha yavaştı, çünkü rclone `mpn` programını 109 MB yapıyordu ve her başlatma yaklaşık 100 ms uzuyordu; panel de her sayfa için `mpn` programını birkaç kez çalıştırıyor. Artık rclone, ikinci bir program olan `/usr/local/bin/mpn-cloud` içinde gelir (aynı kaynak rclone ile derlenmiş). `mpn` yalnızca bir depolamayı bağlamak ve yedekleri kopyalamak, listelemek veya getirmek için bu programı çalıştırır. `mpn` yeniden 19 MB oldu ve 1 vCPU'lu bir sunucuda 0,18 s yerine 0,02 s'de başlıyor.
- Dış depolama listesi, rclone listesinden üretilen depolama için `cld.kind.azureblob` gibi çeviri anahtarlarını gösteriyordu. Artık her biri adını, açıklamasını ve ipucunu gösterir; bir arama kutusu listeyi süzer.

### Değiştirildi

- Güncelleme, Settings içindeki bir bölüm yerine ana menüdeki **Update** ile kendi sayfasına sahip oldu.
- Panel ve dokümantasyon sitesi varsayılan olarak İngilizcedir. Vietnamca veya Çince isteyen bir tarayıcı bu dili alır; dil menüsü yine de değiştirmeye izin verir. `/en/` altındaki eski dokümantasyon adresleri yenilerine yönlendirilir.

### Yükseltme notları

- `mpn update`, panelin Update düğmesi ve kurucu her iki programı da indirir. Yalnızca `mpn` bilen 1.2.0 ile güncellenmiş bir makine, yeni `mpn` güncellemenin sonunda `mpn panel migrate -apply` çalıştırdığında `mpn-cloud` programını alır.
## [1.2.0] - 2026-11-18

### Eklendi

- Paneli arayüzden (Settings, Updates) veya `mpn update -apply` ile güncelleyin. Her sürümün `SHA256SUMS` dosyası minisign ile imzalanır ve panel, yalnızca imzası programa gömülü anahtarla eşleşen bir sürümü kabul eder. İmzalı yorum sürüm numarasını belirtir; böylece eski bir sürüm yeni gibi gösterilemez. Çalışan program `/usr/local/bin/mpn.prev` olarak saklanır ve güncellemeden sonra panel yanıt vermezse geri yüklenir.
- Sunucu dışı yedek kopyaları artık rclone üzerinden gider: Google Drive, S3 (Cloudflare R2, AWS, Wasabi…), Backblaze B2, SFTP, WebDAV (Nextcloud, ownCloud) ve FTP/FTPS. Bağlantı, panel bir test dosyasını yazıp okuyup sildikten sonra kaydedilir. Form rclone'a yalnızca sabit bir listedeki alanları iletir; bu yüzden hiçbir seçenek bir komut çalıştıramaz veya makinedeki bir dosyayı okuyamaz.
- Web siteleri Cloudflare arkasındayken ziyaretçilerin gerçek adreslerini görme seçeneği (Security veya `mpn security cloudflare -on -apply`). nginx adresi `CF-Connecting-IP` başlığından alır, ancak yalnızca Cloudflare'in yayımlanmış ağlarından gelen bağlantılarda. Varsayılan olarak kapalıdır.
- MariaDB veya MySQL kurulumu phpMyAdmin'i de kurar; böylece Databases sekmesi onu hemen açabilir.
- `mpn panel migrate`, eski bir sürümle kurulmuş makineyi yeni kurulumun yazdığı yapılandırmaya getirir. Kurucu ve `mpn update` bunu çalıştırır.

### Değiştirildi

- Panel, `127.0.0.1:8780` yerine systemd'nin oluşturup koruduğu `/run/mpn-web/web.sock` Unix soketini dinler (`mpn-web.socket`). Yalnızca nginx ve phpMyAdmin (`mpn-front` grubu) bağlanabilir. Soket, panel yeniden başlarken de kalır; bu yüzden başka bir program yerine geçemez. `X-Real-IP` içindeki istemci adresi yalnızca panel bu soketi dinlediğinde güvenilir kabul edilir.
- Yeni Node.js ve Python siteleri (Debian, Ubuntu) `/run/mpn-app/<site>/app.sock` Unix soketini dinler ve bir TCP portu açmaz. Yalnızca nginx bağlanabilir. Soket yolu `SOCKET` içinde bulunur; Node.js'in `listen(process.env.PORT)` çağrısı yolu kabul ettiği için `PORT` de aynı yolu tutar. Port alanı boşsa soket kullanılır; bir port numarası verilirse uygulama eskisi gibi `127.0.0.1` üzerinde dinler. Mevcut siteler portlarını korur. RHEL ailesinde uygulamalar hâlâ bir port kullanır.
- `/setup` kurulum sayfası yalnızca tek kullanımlık anahtar içeren bir bağlantıyla açılır. Kurucu bunu yazdırır, SSH oturum açma mesajı hesap oluşturulana kadar bunu gösterir ve `mpn web setup-link` bunu yeniden yazdırır. Önceden `/setup` sayfasını ilk açan kişi hesabı oluşturuyordu.
- Node.js yalnızca `SHASUMS256.txt` dosyası bir Node.js sürümleyicisinin geçerli imzasını taşıdığında kurulur. İmza, mpn'e gömülü 29 anahtarla `gpgv` üzerinden denetlenir; bu nedenle ne nodejs.org ne de bir ayna anahtarları seçebilir. `gpgv` temel paketlerde bulunur.
- Bir yedeğin MANIFEST dosyası her dosyanın SHA-256 değerini ve makinenin kendi anahtarıyla (`/etc/mpn/backup.key`, mod 0600) üretilmiş bir HMAC'i içerir. Sunucu dışı depolamadan indirilen bir yedek bu makine tarafından imzalanmış olmalı ve her dosya kendi toplamıyla eşleşmelidir.
- Elle yazılmış bir vHost, `/var/log/mpn/sites/<site>/` dışına günlük yazamaz; dosya okuyan veya tüm makineyi etkileyen yönergeler (`include`, `load_module`, site sertifika klasörleri dışındaki `ssl_certificate`, `*_temp_path`, `*_cache_path`, `user`, `pid`…) reddedilir. nginx, worker hesabına geçmeden önce günlük dosyalarını root olarak açar.
- Laravel, WordPress ve CodeIgniter'in zaten kullandığı gibi `DB_HOST=localhost` (Unix soketi üzerinden) alır.
- İki faktörlü kimlik doğrulama QR kodu, bakımı yapılmayan go-qrcode kütüphanesi yerine panelin kendi kodu tarafından çizilir.
- Root olarak çalışan komutlar ve işlemler, bir sitenin ana dizininde açık klasör tanımlayıcıları üzerinden klasörler oluşturur ve sembolik bağlantıları asla izlemez; böylece site hesabı root'u başka bir dosyaya yönlendirmek için sembolik bağlantı kullanamaz.
- Başka bir siteye daha yakın bir ada sahip veritabanı oluşturulamaz (örneğin `blog-shop` sitesi varken `blog_shop`).
- Bir parolanın özetlenmesini bekleyen çok fazla oturum açma varsa panel sıraya koymak yerine hemen 429 yanıtı verir; böylece parola tahmin etme saldırısı tüm CPU'yu tüketemez.
- Herkese açık kaynak kod testleri içerir ve GitHub Actions her push'ta gofmt, vet, testleri ve govulncheck'i çalıştırır.

### Yükseltme notları

- 1.1.x ile alınan yedekler imzasız olduğundan artık sunucu dışı depolamadan indirilemez. Makinede saklanan yedekler eskisi gibi geri yüklenir.
- Elle yazılmış vHost'u `include` kullanan veya günlüğünü başka yere yazan bir site, bu kısım düzeltilene kadar bir sonraki uygulamada hata bildirir.

## [1.1.1] - 2026-11-14

### Düzeltildi

- Web kök dizini `htdocs` altında olduğunda, örneğin Laravel, Flarum veya Symfony için `htdocs/public`, yedeklemeler artık tüm `htdocs` klasörünü arşivler. Önceden bir yedek yalnızca `public/` içeriyordu ve `config.php`/`.env`, `storage` (yüklenen dosyalar) ve `vendor` eksikti; bu yüzden geri yüklemeden sonra site yeniden çalışamıyordu. Web kök dizini doğrudan `htdocs` olan siteler değişmedi.
- Bu yedeklerin MANIFEST dosyasına yeni bir satır eklendi, `files_root=htdocs`; geri yükleme buna dayanır. Eski yedekler (yalnızca web kök dizinini içerenler) yine eskisi gibi web kök dizinine açılır. mpn 1.1.0 ve daha eskisi yeni MANIFEST'i okuyamaz; bu yüzden yeni yedekleri geri yüklemeden önce güncelleyin.

## [1.1.0] - 2026-11-13

### Eklendi

- AlmaLinux, Rocky Linux ve CentOS Stream 9 ile 10 üzerinde, hem x86_64 hem arm64 için çalışır. Nginx 1.28.3, nginx.org'dan gelir ve `dnf versionlock` ile tutulur; PHP 7.4 ve sonrası Remi'den (EPEL ile birlikte) gelir; PHP 7.0 ile 7.3, ModSecurity modülü ve OWASP CRS 4.25.2, mpn-packages'in [el-r1](https://github.com/marixdev/mpn-packages/releases/tag/el-r1) sürümünden gelir; PageSpeed ise [nginx-1.28.3-r3](https://github.com/marixdev/mpn-packages/releases/tag/nginx-1.28.3-r3) sürümünden gelir. Her indirme sabitlenmiş bir SHA-256 ile denetlenir.
- MariaDB, rpm.mariadb.org'dan; MySQL ise repo.mysql.com'dan gelir; iki deponun imzalama anahtarları parmak izine göre denetlenir. EL10 yalnızca MySQL 8.4 içerir.
- SELinux etkin kalır: panel, web sitesi klasörlerini, günlükleri, PHP-FPM soketlerini, Python sitelerinin sanal ortamlarını, Node.js'i, posta kutularını ve panelin portunu etiketler; siteler veritabanlarına ve dış hizmetlere erişebilsin diye `httpd_can_network_connect` seçeneğini açar.
- Kurucu firewalld'yi kapatır, çünkü panel güvenlik duvarını nftables ile yönetir.
- RHEL ailesinde posta: posta kutusu parolaları bcrypt (`BLF-CRYPT`) ile özetlenir, çünkü orada Dovecot argon2 desteklemez; OpenDKIM, loopback üzerinde 8891 portunu dinler, çünkü SELinux politikası Postfix'in soketine bağlanmasına izin vermez.

### Değiştirildi

- nginx modülleri artık mpn-packages deposunda bulunur (önceden mpn-nginx-modules idi; eski adres oraya yönlendirir).

## [1.0.3] - 2026-11-13

### Eklendi

- ARM makinelerde çalışır (arm64, aarch64). Kurucu aarch64'ü tanır ve `mpn_linux_arm64` dosyasını indirir. arm64 için PageSpeed ve ModSecurity modülleri [nginx-1.28.3-r2](https://github.com/marixdev/mpn-packages/releases/tag/nginx-1.28.3-r2) sürümünden gelir (GitHub'ın ARM çalıştırıcılarında derlendi, SHA-256 her işletim sistemi ve mimari için sabitlendi). Web postası [mpn-mail 1.0.2](https://github.com/marixdev/mpn-mail/releases/tag/v1.0.2) sürümüne geçer; bu sürümde `mpn-mail_linux_arm64` derlemesi vardır.
- Postayı açmak, Postfix kurulmadan önce 25 portunu tutacak mevcut posta sunucularını (Exim, Sendmail, OpenSMTPD) kaldırır. Bunları elle kaldırmanızı istemek yerine işlem devam eder.

### Düzeltildi

- Debian 13'te (ve Ubuntu 26.04'te) posta açılabilir: panel Dovecot 2.4'ü tanır ve `dovecot.conf` dosyasını yeni sözdizimiyle yazar (`dovecot_config_version`, `mail_driver`, `quota_storage_size` kotası). Dovecot 2.3 eski yapılandırmayı korur.
- Temel paketler adımı `cron`'u kurar ve etkinleştirir: bazı Debian 13 imajlarında bu yoktur, bu yüzden Cron sekmesi hiçbir işi çalıştıramıyordu.

## [1.0.2] - 2026-11-12

### Eklendi

- Dosya yöneticisinde sağ tık menüsünde, birden fazla öğe seçildiğinde çubukta ve Ctrl+X, Ctrl+C, Ctrl+V ile Cut, Copy ve Paste bulunur. Kesilen veya kopyalanan öğeler açık tarayıcı sekmesinde web sitesi bazında hatırlanır; böylece başka bir klasöre geçip orada yapıştırabilirsiniz. Bir klasöre sağ tıklamak, o klasöre yapıştırır.
- Orijinalin bulunduğu klasöre kopyalamak, kopyayı `name (copy).ext`, `name (copy 2).ext` vb. olarak adlandırır. Kopyalar orijinalin izinlerini korur; bağlantılar ve özel dosyalar atlanır.

### Güvenlik

- Yapıştırma asla üzerine yazmaz: hedef klasörde bir ad zaten varsa hiçbir şey taşınmaz veya kopyalanmaz. Bir klasör kendisine veya alt klasörlerinden birine yapıştırılamaz ve hiçbir şey web sitesinin ana klasöründen dışarı çıkamaz.

## [1.0.1] - 2026-11-12

### Eklendi

- Vietnamca ve İngilizce'nin yanında Basitleştirilmiş Çince arayüzü (`zh`). Üst çubuktaki dil düğmesiyle, oturum açma sayfasında ve `/setup` sayfasında seçilebilir; ilk ziyarette panel tarayıcının `Accept-Language` değerine göre seçer.
- JetBrains Mono Çince karakter içermediği için yazı tipi yığınına PingFang SC, Microsoft YaHei ve Noto Sans CJK SC eklendi.

### Değiştirildi

- Web postası, Çince destekleyen ve panelin diline uyan [mpn-mail 1.0.1](https://github.com/marixdev/mpn-mail/releases/tag/v1.0.1) sürümüne geçer.
- Overview sekmesindeki PHP ayarlarının açıklamaları artık seçilen dili izler; önceden her zaman Vietnamcaydı.
- README artık İngilizce ve Çince olarak da mevcut ([README.zh.md](README.zh.md)), eşlik eden depolar tablosuyla (mpn-mail, mpn-nginx-modules).

## [1.0.0] - 2026-11-12

İlk sürüm: PHP, Node.js, Python, statik ve proxy web siteleri; Let's Encrypt SSL; MariaDB/MySQL ve phpMyAdmin; e-posta ve mpn-mail 1.0.0 web postası; yedeklemeler; güvenlik duvarı, ModSecurity, fail2ban, 2FA; izleme; Vietnamca ve İngilizce arayüz.

[1.2.0]: https://github.com/marixdev/mini-panel/compare/v1.1.1...v1.2.0
[1.1.1]: https://github.com/marixdev/mini-panel/compare/v1.1.0...v1.1.1
[1.1.0]: https://github.com/marixdev/mini-panel/compare/v1.0.3...v1.1.0
[1.0.3]: https://github.com/marixdev/mini-panel/compare/v1.0.2...v1.0.3
[1.0.2]: https://github.com/marixdev/mini-panel/compare/v1.0.1...v1.0.2
[1.0.1]: https://github.com/marixdev/mini-panel/compare/v1.0.0...v1.0.1
[1.0.0]: https://github.com/marixdev/mini-panel/releases/tag/v1.0.0
