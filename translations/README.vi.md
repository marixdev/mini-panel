<p align="center"><img src="../logo.svg" alt="Mini Panel" width="72"></p>

<h1 align="center">Mini Panel</h1>

<p align="center">
Bảng điều khiển hosting nhẹ cho VPS nhỏ, viết bằng Go. Một tệp chạy duy nhất, chạy tốt trên máy 1 vCPU / 256 MiB RAM.<br>
<a href="https://mpanel.biz">mpanel.biz</a> · <a href="https://mpanel.biz/install/">Cài đặt</a> · <a href="https://github.com/marixdev/mini-panel/releases">Bản phát hành</a> · <a href="https://demo.mpanel.biz">Demo</a> · <a href="https://t.me/minipanelbiz">Telegram</a>
</p>

<p align="center"><a href="../README.md">English</a> · <b>Tiếng Việt</b> · <a href="README.zh.md">简体中文</a> · <a href="README.ja.md">日本語</a> · <a href="README.ko.md">한국어</a> · <a href="README.de.md">Deutsch</a> · <a href="README.fr.md">Français</a> · <a href="README.es.md">Español</a> · <a href="README.pt.md">Português (Brasil)</a> · <a href="README.id.md">Bahasa Indonesia</a> · <a href="README.ru.md">Русский</a> · <a href="README.tr.md">Türkçe</a> · <a href="README.th.md">ไทย</a> · <a href="README.fil.md">Filipino</a></p>

---

## Cài đặt

Đăng nhập VPS bằng root rồi chạy:

```sh
curl -fsSL https://mpanel.biz/install.sh | sh
```

Bộ cài kiểm chữ ký minisign của SHA256SUMS và checksum chương trình. PHP, Node.js và cơ sở dữ liệu là tùy chọn.

Nginx 1.30.9 trên mọi họ hệ điều hành. PageSpeed có trên Debian/Ubuntu, EL và Alpine amd64/arm64 với cấu hình RAM đầy đủ (từ 512 MiB danh định); ModSecurity là tùy chọn. Giữ SELinux ở chế độ enforcing.

Cài xong, mở liên kết thiết lập được in ra (`https://<IP>:2610/setup?t=…`) để tạo tài khoản quản trị. Liên kết có khoá dùng một lần và chỉ dùng được cho tới khi có tài khoản; `mpn web setup-link` in lại liên kết.

Tùy chọn: `MPN_VERSION=1.0.2` để cài một bản cố định, `MPN_PANEL_PORT=2610` để đổi cổng panel.

**Hệ điều hành:** Ubuntu 22.04, 24.04, 26.04, Debian 12, 13, và AlmaLinux, Rocky Linux, CentOS Stream 9, 10; kiến trúc x86_64 hoặc arm64 (aarch64). Trên họ RHEL, SELinux vẫn bật và firewalld bị tắt (panel quản lý tường lửa bằng nftables).


## Hỗ trợ và giới hạn của 1.5.0

- RAM tối thiểu 256 MiB; khuyến nghị 512 MiB. Ở 256 MiB có website tĩnh, reverse proxy, PHP và CLI SQLite; quản lý cơ sở dữ liệu, dịch vụ nặng và ứng dụng nền bị ẩn. 128 MiB chỉ cố gắng hoạt động, không hỗ trợ chính thức.
- Alpine Linux 3.25 (amd64/arm64) dùng OpenRC và gói musl gốc. Panel HTTPS cố định cổng 2610; website mặc định công khai (80/443), SSH/SFTP độc lập. Alpine chưa có MySQL; MariaDB, PostgreSQL và Valkey (giao thức Redis) có trên cấu hình đầy đủ.
- Sửa nhận diện RAM trên systemd: giới hạn bộ nhớ của tiến trình Panel không còn làm ẩn tính năng trên VPS đủ RAM.
- Nginx 1.30.9 trên mọi họ hệ điều hành. PageSpeed có trên Debian/Ubuntu, EL và Alpine amd64/arm64 với cấu hình RAM đầy đủ (từ 512 MiB danh định); ModSecurity là tùy chọn. Giữ SELinux ở chế độ enforcing.
- PHP 5.6, 7.0–7.4, 8.0–8.5 và Node.js 18/20/22/24/26; bản cũ chỉ để tương thích. Tổng quan website → Tiện ích PHP cho bật/tắt theo website; ionCube được chuẩn bị khi tương thích, mặc định không tải cho tới khi bật. Module tích hợp sẵn hoặc không khả dụng không thể bật/tắt.
- SQLite là tùy chọn và không cần daemon. Cài SQLite tại Dịch vụ; trên cấu hình đầy đủ, Website → Cơ sở dữ liệu cho tạo, xóa và quản lý tệp riêng ngoài web root. Trình quản lý HTML sửa bản ghi/bảng, nhập/xuất JSON, CSV và SQL INSERT giá trị trực tiếp (100 bản ghi / 64 KiB mỗi lần nhập; xuất theo trang). Không chạy SQL tùy ý hoặc khôi phục dump toàn bộ. Dùng sao lưu có chữ ký để phục hồi đầy đủ.
- Cài đặt tài khoản cho phép dùng TOTP chỉ đăng nhập hoặc bảo vệ các thao tác nhạy cảm được chọn, có thể thay đổi về sau. Quyền được cấp không áp dụng lại khi tạo lại website. Cấu hình nginx thô chỉ dành cho quản trị viên toàn cục. Vé trình quản lý DB giới hạn phạm vi và thời hạn.
- Sao lưu bao gồm snapshot SQLite nhất quán với WAL; khôi phục được kiểm tra và không ghi đè ID SQLite đã có. Trên Alpine, DNS Agent chạy OpenRC riêng; DNS có thẩm quyền cần TCP và UDP 53.

- Alpine 3.25: nếu thiếu curl, chạy `apk add curl`. Website mặc định công khai qua IPv4 và IPv6 (80/443); mở các cổng tương ứng trên tường lửa nhà cung cấp. Panel cố định cổng 2610. Sao lưu trước khi nâng cấp; phục hồi chương trình không phải phục hồi toàn bộ dữ liệu. Alpine hỗ trợ gỡ Mini Panel từ trang Cập nhật hoặc bằng lệnh `mpn uninstall`, có tùy chọn sao lưu website trước. Hãy xuất dữ liệu email và DNS riêng trước khi gỡ.
- Dịch vụ nền systemd, vhost tùy chỉnh thô và hướng dẫn log systemd áp dụng cho Debian/Ubuntu và EL, không áp dụng cho Alpine. Trên Alpine dùng log website hiện có. Chỉnh sửa vhost thô trên hệ hỗ trợ chỉ dành cho quản trị viên toàn cục.
- Trên Alpine, cấu hình đầy đủ (từ 512 MiB RAM danh định) hỗ trợ trình quản lý WordPress và cài ứng dụng PHP một lần nhấp trên Nginx hoặc Apache Hybrid, dùng PHP gốc hoặc biên dịch từ nguồn theo yêu cầu tối thiểu của từng ứng dụng (WordPress ≥7.4; Laravel/Yii ≥8.2; CodeIgniter/CakePHP ≥8.2; phpBB ≥7.2). PHP 8.1/8.2 dùng mô-đun intl đã xác minh khi cần. Khuyến nghị 1 GiB RAM cho ứng dụng Composer. PHP cũ chỉ dành cho tương thích; trình cài không bỏ qua kiểm tra bảo mật dependency. SSH/SFTP bật riêng theo website.

[ionCube](https://github.com/marixdev/mini-panel/blob/main/docs/ioncube-compatibility.md)


## Tính năng

- **Website:** PHP 5.6 và 7.0 đến 8.5 (mỗi site một pool PHP-FPM), Node.js 18 đến 24, Python, site tĩnh và proxy ngược. Mỗi site có tài khoản hệ thống riêng, tên miền, SSH/SFTP, trình quản lý tệp, terminal trên web, cron, nhật ký và vHost tự sửa (kiểm bằng `nginx -t` trước khi nạp).
- **Cài ứng dụng:** WordPress, Laravel, CodeIgniter 4, CakePHP, Yii 2, kèm trang quản lý WordPress (cập nhật, plugin, giao diện).
- **SSL:** Let's Encrypt có kiểm tra DNS trước và tự gia hạn, chứng chỉ riêng, tạo CSR. Panel cũng có chứng chỉ riêng cho chính nó.
- **Cơ sở dữ liệu:** MariaDB hoặc MySQL, mỗi cơ sở dữ liệu một người dùng, phpMyAdmin đăng nhập bằng tài khoản tạm.
- **Email** (mặc định tắt): Postfix, Dovecot, OpenDKIM. Tên miền, hộp thư và bí danh quản lý trong từng website, hiện sẵn bản ghi MX/SPF/DKIM/DMARC và có thể thêm thẳng vào Cloudflare. Web mail [mpn-mail](https://github.com/marixdev/mpn-mail) tự thoát khi không ai dùng.

  Mở **Website → Email**. Form tạo hộp thư điền sẵn mật khẩu ngẫu nhiên và cho phép sửa. Để tạo tối đa 50 hộp thư một lần, tải lên tệp CSV UTF-8, Excel `.xlsx` hoặc TXT UTF-8 (tối đa 256 KiB). CSV và trang tính đầu tiên của Excel dùng các cột `address,password,quota_mb` theo thứ tự. TXT ghi một địa chỉ mỗi dòng. Dùng địa chỉ đầy đủ thuộc tên miền email của website hoặc tên hộp thư như `support`. Để trống mật khẩu để hệ thống tự sinh. Sao chép mật khẩu được tạo từ kết quả trước khi rời trang.
- **Sao lưu:** hằng đêm, giữ 7 bản, khôi phục từ giao diện, chép ra ngoài máy chủ qua rclone: Google Drive, S3 (Cloudflare R2, AWS, Wasabi), Backblaze B2, SFTP, WebDAV hoặc FTP. MANIFEST của mỗi bản được ký bằng khoá riêng của máy.
- **Bảo mật:** tường lửa nftables không khóa nhầm SSH và cổng panel, ModSecurity với OWASP CRS, fail2ban, xác thực hai bước (TOTP), địa chỉ thật của khách khi site đi qua Cloudflare.
- **Giám sát:** CPU, bộ nhớ, tải, mạng, ổ đĩa và trạng thái dịch vụ trong 24 giờ.
- **Cập nhật:** từ mục **Cập nhật** trên menu chính hoặc `mpn update -apply`; bản phát hành chỉ được cài khi chữ ký khớp với khoá dựng sẵn trong chương trình.
- **Giao diện** 14 ngôn ngữ (tiếng Anh, tiếng Việt, tiếng Trung giản thể, tiếng Nhật, tiếng Hàn, tiếng Đức, tiếng Pháp, tiếng Tây Ban Nha, tiếng Bồ Đào Nha (Brazil), tiếng Indonesia, tiếng Nga, tiếng Thổ Nhĩ Kỳ, tiếng Thái, tiếng Filipino), sáng và tối.

## Cách hoạt động

- `mpn web` phục vụ giao diện bằng một người dùng không có quyền root. Nó nghe trên socket Unix `/run/mpn-web/web.sock` do systemd giữ, chỉ nginx và phpMyAdmin mở được, và đứng sau nginx có TLS.
- App Node.js và Python nghe trên socket Unix riêng (`/run/mpn-app/<site>/app.sock`, đường dẫn nằm trong `SOCKET` và `PORT`) mà chỉ nginx kết nối được. Trên họ RHEL, app nghe một cổng của `127.0.0.1`.
- `mpn root` là trình hỗ trợ chạy bằng root, nghe trên socket Unix và chỉ nhận một danh sách thao tác cố định. Mỗi giá trị được kiểm tra lại trước khi thành đối số dòng lệnh, không qua shell.
- Mật khẩu, khóa riêng và chứng chỉ đi qua đầu vào chuẩn, không nằm trong đối số, log hay cơ sở dữ liệu.
- Mọi thay đổi trên máy là một kế hoạch gồm nhiều bước, mặc định chỉ xem thử và chạy thật khi có `-apply`. Nếu `nginx -t` hoặc một bước lỗi, tệp cũ được khôi phục.
- nginx được ghim ở 1.30.9 trên mọi hệ điều hành (từ nginx.org, khoá bằng `apt-mark hold` hoặc `dnf versionlock`), nên `apt upgrade` hay `dnf upgrade` không làm hỏng các mô-đun đã build cho bản đó ([mpn-packages](https://github.com/marixdev/mpn-packages)). Mọi tệp tải về đều được so với mã SHA-256 ghi sẵn trong mã nguồn, và bản phát hành Node.js còn phải có chữ ký hợp lệ của người phát hành Node.js.
- Dữ liệu của panel nằm trong SQLite, `/var/lib/mpn/mpn.db` quyền 0600.

## Các repo đi kèm

Panel tải các thành phần sau từ bản phát hành của chúng và so mã SHA-256 đã ghim trong mã nguồn:

| Repo | Panel dùng để | Ghim ở |
|---|---|---|
| [marixdev/mpn-mail](https://github.com/marixdev/mpn-mail) | Web mail ở `/webmail/` (bản tùy biến của lilmail) | `internal/mail/webmail.go` |
| [marixdev/mpn-packages](https://github.com/marixdev/mpn-packages) | Mô-đun PageSpeed và ModSecurity build cho nginx 1.30.9; PHP 5.6, 7.0 đến 7.3 và OWASP CRS cho AlmaLinux, Rocky Linux, CentOS Stream | `internal/installer/nginx.go`, `internal/installer/el.go` |

## Dòng lệnh

```
mpn version | update | tune | plan | site | db | backup | cron | firewall | security | panel | cloud | app | wp | mail | services | root | web
```

Thêm `-h` sau lệnh con để xem các cờ. Lệnh thay đổi máy mặc định chỉ xem thử và cần `-apply`. Quên mật khẩu: `mpn web passwd`. Mất ứng dụng xác thực: `mpn web 2fa-off`.

| Thứ | Nơi |
|---|---|
| Tệp chạy | `/usr/local/bin/mpn`, và `/usr/local/bin/mpn-cloud` (cùng chương trình kèm rclone, để chép ra ngoài máy chủ) |
| Cơ sở dữ liệu của panel | `/var/lib/mpn/mpn.db` |
| Chứng chỉ của từng site | `/etc/mpn/certs/<site>/` |
| Log nginx của từng site | `/var/log/mpn/sites/<site>/` |
| Bản sao lưu | `/var/backups/mpn/<site>/<thời điểm>/` |
| Khoá ký bản sao lưu | `/etc/mpn/backup.key` |
| Dịch vụ | `mpn-root`, `mpn-web.socket`, `mpn-web`, `mpn-renew.timer`, `mpn-backup.timer` |

## Build từ mã nguồn

Cần Go 1.27 trở lên:

```sh
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -o mpn ./cmd/mpn
```

Chạy test bằng `go test ./...`; CI chạy gofmt, vet, test và govulncheck ở mỗi lần đẩy ([ci.yml](../.github/workflows/ci.yml)). Bản phát hành được build và ký bằng GitHub Actions khi đẩy tag `v*` ([release.yml](../.github/workflows/release.yml)); ghi chú phát hành lấy từ mục của phiên bản đó trong [CHANGELOG.md](../CHANGELOG.md) (tiếng Anh). Sau khi sửa template trong `internal/web`, dựng lại CSS bằng Tailwind v4: `tailwindcss -i assets/input.css -o assets/app.css --minify`. Trình soạn mã CodeMirror được dựng trong `tools/editor`.

## Giấy phép

Mini Panel phát hành theo [GNU General Public License v3.0](../LICENSE). Thư viện bên thứ ba và giấy phép của chúng được liệt kê trong [NOTICE](../NOTICE).
