# Backlog

> Việc đã bàn nhưng chưa làm. Mỗi mục ghi: vì sao, đặt ở đâu, làm gì trước. Cập nhật 2026-12-10.

## Ưu tiên

| # | Việc | Chỗ | Cỡ |
|---|---|---|---|
| B1 | Panel đứng sau Cloudflare Tunnel / reverse proxy | Bản vá trên `feat/ui-v2` | Nhỏ |
| B2 | RFC-001 giai đoạn 4: UI Hub, ký trong trình duyệt | `feat/fleet-hybrid` | Lớn |
| B3 | RFC-001 giai đoạn 3: chạy thử trên VM | `feat/fleet-hybrid` | Nhỏ |
| B4 | RFC-002: giới hạn tài nguyên theo site (hosting plans) | RFC mới | Lớn |
| B5 | RFC-003: trình quản lý DB viết bằng Go | RFC mới | Lớn |
| B6 | ARI (RFC 9773) cho `internal/acme` | Panel đơn lẻ | Nhỏ |

---

## B1. Panel sau Cloudflare Tunnel / reverse proxy

**Nguồn:** báo lỗi của người dùng (Armbian, Pterodactyl, cloudflared, `dash.chikosr.my.id`).

**Nguyên nhân:**
- mpn-web chấp nhận Host khi Host là IP, là `localhost`, có trong cờ `-host`, hoặc có trong `/etc/mpn/panel-hosts` (`internal/web/hostsfile.go`).
- Tên chỉ được ghi vào `panel-hosts` khi cài chứng chỉ panel thành công (`installPanelCert`, `cmd/mpn/panelssl.go`). Sau tunnel thì Let's Encrypt HTTP-01 không qua, nên tên không bao giờ được ghi, và request bị trả "unknown host".
- Cloudflare Origin CA không nối về root mà trình duyệt tin, nên báo `ssl-untrusted`. Form đã có ô "Install even if browsers do not trust…", nhưng thông báo lỗi không chỉ tới ô đó.

**Cách xử lý cho người dùng (trả lời issue):** chạy `echo dash.chikosr.my.id | sudo tee /etc/mpn/panel-hosts`, không cần restart. Muốn dùng Origin CA thì tick ô cho phép chứng chỉ không được tin.

**Việc cần làm:**
1. Thêm mục "Tên panel" ở trang Security để khai báo tên mà không cần chứng chỉ. Ghi bằng op mới (nhóm `open`), có kiểm tra `ValidDomain`.
2. Thông báo `ssl-untrusted` của panel SSL và site SSL chỉ thẳng tới ô cho phép.
3. **Lỗi bảo mật:** sau tunnel, `X-Real-IP` luôn là `127.0.0.1`. Throttle đăng nhập gộp mọi người vào một khóa; fail2ban bỏ qua 127.0.0.1. Thêm tùy chọn tin `CF-Connecting-IP`, chỉ khi kết nối đến từ loopback hoặc từ dải IP của Cloudflare, và nginx đặt lại header đó (giống `X-Real-IP` hiện nay).
4. Nhánh DNS-01 Cloudflare cho chứng chỉ panel đã có trong `internal/acme`. Xem lại vì sao người dùng không đi được đường này (UI có cho chọn không).

**Liên quan fleet:** Hub ở giai đoạn 4 cũng có thể chạy sau tunnel, và mục 3 áp dụng nguyên cho Hub.

---

## B2. RFC-001 giai đoạn 4

Tạm dừng ngày 2026-12-10. Cần chốt trước khi làm:
1. **Crypto trong trình duyệt:** hash-wasm `argon2.umd.min.js` (4.13.0, 30 KB, MIT, integrity npm `sha512-GrWl7wsV…` đã kiểm) cộng WebCrypto (AES-GCM, Ed25519). Phương án khác: Go WebAssembly (~2,7 MB, ~800 KB gzip). Nghiêng về hash-wasm.
2. **Nơi chạy UI Hub:** cổng HTTPS riêng do `mpn fleet hub serve` mở, hay gắn vào mpn-web local. Nghiêng về cổng riêng (không phải nới quyền giữa `mpn-web` và `mpn-hub`).
3. **Phạm vi:** lõi Beta (đăng nhập + 2FA, danh sách server, trang server, op đọc/ghi, hộp thoại ký, lịch sử job, test IDOR) trước; delegation Operator để sau.

Dữ liệu đầu vào: `docs/rfc/001-stage0-inventory.md`. Không dùng `serverIP` và `footer()` của Hub cho trang node.

## B3. RFC-001 giai đoạn 3 trên VM

Code xong (commit 9c6e531), chưa chạy trên máy thật. Kiểm: `metrics.batch` đến Hub, kill `mpn-agent` giữa một job dài (vd `backup.create`), rồi khởi động lại agent → job từ `unknown` thành `succeeded`, không chạy lại. Đo RSS của `mpn-agent` và `mpn-hub` trên VPS 1 GB (phần còn thiếu của giai đoạn 0).

---

## B4. RFC-002: giới hạn tài nguyên (hosting plans)

**Nguồn:** đề xuất của người dùng.

**Đã có:** `MemoryMax` cho app Node/Python (`internal/unit`), slice chung cho service nền (`mpn-bg.slice`), `pm.max_children` cho pool PHP-FPM (`internal/tune`).

| Mục | Khả thi | Cách làm |
|---|---|---|
| CPU/RAM Node, Python, service nền | Dễ | Thêm `CPUQuota`, cho chỉnh theo site |
| CPU/RAM PHP | Trung bình | Các pool chung một master PHP-FPM, không tách cgroup được. Bản đầu: `pm.max_children`, `memory_limit`, `request_terminate_timeout` |
| `limit_rate` theo domain | Dễ | Một dòng trong vhost |
| Số DB | Dễ | Panel tự tạo DB, tự đếm |
| Dung lượng DB | Trung bình | Đo định kỳ, vượt thì thu quyền ghi |
| Đĩa, inode | Khó | Project quota cần ext4 `prjquota` hoặc XFS. Bản đầu: đo + cảnh báo; chỉ chặn khi filesystem hỗ trợ |
| Traffic theo tháng | Trung bình | Đếm từ access log, vượt thì tạm khóa site |

**Thứ tự:** (1) CPU/RAM cho Node/Python/nền + `limit_rate`; (2) PHP qua pool, đo đĩa và cảnh báo; (3) thực thi quota. Op mới xếp vào nhóm `site` của policy. "Gói" định nghĩa ở Hub và áp xuống node làm sau RFC-001 giai đoạn 4.

---

## B5. RFC-003: trình quản lý DB bằng Go

phpMyAdmin và Adminer vẫn là tùy chọn cài.

**Lợi ích:** máy không có PHP không phải cài PHP chỉ để quản lý DB (tiết kiệm 30–60 MB của một pool). Dùng lại user DB tạm (`internal/dbadmin/temp.go`). Chạy từ xa qua agent được, còn phpMyAdmin/Adminer thì chỉ local (bảng giai đoạn 0).

**MVP:** MySQL/MariaDB và PostgreSQL; xem bảng, phân trang, sửa/xóa dòng, chạy SQL, import/export qua `mysqldump`/`pg_dump`.

**Thiết kế:** làm theo dạng op/API ngay từ đầu, không gắn chặt vào trang HTML. Kết quả phân trang để vừa khung 256 KB của fleet.

**Chế độ fleet:** ký từng câu SQL thì không dùng nổi. Cần kiểu duyệt mới: ký một lần cho một phiên, giới hạn theo DB và thời gian (vd 30 phút). Làm chung với terminal và file manager từ xa (RFC-001 giai đoạn 5), dùng chung cơ chế phiên đã ký.

**Lưu ý:** driver MySQL và pgx làm binary nặng thêm vài MB.

---

## B6. ARI cho `internal/acme`

**Kết luận đã chốt:** không thay `internal/acme` bằng nginx-acme (`ngx_http_acme_module`). Lý do:
- Module không có dns-01; `internal/acme` có (Cloudflare), là đường duy nhất cho máy sau NAT/tunnel và cho wildcard.
- Chứng chỉ nằm trong shared memory của nginx; `state_path` không có định dạng được tài liệu hóa. Mail (Postfix/Dovecot), trang Security, Telegram alert và `site ssl-info` cần file chứng chỉ.
- Không có hook khi gia hạn; lỗi chỉ nằm trong error log của nginx.
- Fleet: node phải báo trạng thái chứng chỉ cho Hub qua op đọc (`site.sslinfo`), việc này chỉ làm được khi Mini Panel tự làm ACME.

**Việc cần làm:** lấy phần tốt của nginx-acme, thêm ARI (RFC 9773) vào timer gia hạn hiện có, để CA báo thời điểm nên gia hạn thay vì chỉ dựa vào số ngày còn lại.

Nguồn: [ngx_http_acme_module](https://nginx.org/en/docs/http/ngx_http_acme_module.html), [nginx-acme README](https://github.com/nginx/nginx-acme/blob/main/README.md), [NGINX blog](https://blog.nginx.org/blog/native-support-for-acme-protocol).
