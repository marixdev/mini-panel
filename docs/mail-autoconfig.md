# Cấu hình Thunderbird Android cho Mini Panel

Mini Panel tạo hồ sơ công khai cho từng tên miền nhận thư khi bật mail hoặc
thay đổi cấu hình mail. Hồ sơ chứa máy chủ mail đã cấu hình, IMAP 993 qua TLS,
SMTP 587 qua STARTTLS và mẫu tên đăng nhập là địa chỉ email đầy đủ.

## Website có HTTPS do Mini Panel quản lý

Đường dẫn tra cứu trên tên miền nhận thư là
`https://example.com/.well-known/autoconfig/mail/config-v1.1.xml`.
Website phải có vHost mặc định của Mini Panel và chứng chỉ HTTPS hợp lệ. Tên
máy chủ trong hồ sơ cần có chứng chỉ phù hợp cho cả IMAP và SMTP.

Đối với hệ thống đã chạy trước khi nâng cấp, tạo lại hồ sơ từ cấu hình hiện
có và cập nhật vHost mặc định của website. Thay `example` bằng tên website
trong Mini Panel. Lệnh `-reset` chỉ dùng ở đây với vHost mặc định, vì lệnh
này sẽ thay vHost tùy chỉnh nếu có.

```sh
sudo mpn mail autoconfig -apply
sudo mpn site vhost -name example -reset -apply
curl -fsS https://example.com/.well-known/autoconfig/mail/config-v1.1.xml
```

Mở Thunderbird Android, thêm tài khoản bằng địa chỉ email đầy đủ và mật
khẩu hộp thư. Kiểm tra tên máy chủ ứng dụng tìm được, gửi một thư thử, rồi
xác nhận thư đến và thư đã gửi xuất hiện đúng thư mục.

## Website đặt bên ngoài Mini Panel

Xuất XML cho tên miền đã bật mail rồi phục vụ tệp ở đường dẫn HTTPS bên trên.
Cập nhật lại tệp nếu đổi tên máy chủ mail.

```sh
sudo mpn mail autoconfig -domain example.com > config-v1.1.xml
```

Nếu dùng Cloudflare, hostname website có thể đi qua proxy HTTPS. Bản ghi
của hostname IMAP/SMTP cần để **DNS only** khi dùng proxy tiêu chuẩn.

## Kết nối từ ứng dụng MPN Mail

Ứng dụng gọi `GET /.well-known/mpn-mail/v1.json` qua HTTPS. Nhập hostname mail
có chứng chỉ hợp lệ, hoặc hostname HTTPS của Panel hay website đã bật Webmail.
Có thể nhập IPv4, IPv6 có ngoặc vuông hoặc thêm cổng khi HTTPS thực sự phục vụ
địa chỉ đó với chứng chỉ tin cậy. Các lỗi chứng chỉ phải được sửa trên VPS.

API trả về giao của hai danh sách. Tên miền phải được cấu hình nhận thư và
thuộc website đã bật Webmail với HTTPS. API công khai địa chỉ máy chủ, cổng và
kiểu mã hóa kết nối, cùng tên miền tương ứng. API không có tên hộp thư hay
thông tin xác thực.

Sau khi nâng cấp máy chủ đang chạy, làm mới cấu hình giao diện HTTPS để xuất
danh sách. Đối với hostname của website đã bật Webmail, áp dụng lại vHost
mặc định như phần trên. Bản APK chính thức sẽ xuất hiện trong GitHub Releases
của repo Android.
