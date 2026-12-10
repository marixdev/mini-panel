# RFC-001 · Giai đoạn 0: Handler của panel đọc dữ liệu từ đâu

> Bổ sung cho [001-multi-vps-hybrid.md](001-multi-vps-hybrid.md). Lập từ nhánh `feat/fleet-hybrid`, ngày 2026-12-10.

Câu hỏi của giai đoạn 0: khi Hub điều khiển một node từ xa, trang nào của panel chạy được chỉ bằng `ctl.Request` gửi qua agent, và trang nào đang đọc thẳng dữ liệu của máy đang chạy panel.

## Kết luận

- **`internal/web` không đọc database.** Không file nào import `internal/store` hay `database/sql`. Mọi dữ liệu website, audit, backup, cron, mail đều đi qua `Server.Call` (`internal/web/server.go:34`), tức là qua `ctl.Request`.
- Trong khoảng 190 route, khoảng 150 route chỉ dùng op của `ctl`, nên chạy từ xa được nguyên trạng.
- **4 nhóm trang cần dữ liệu riêng của node:** `/monitor`, `/dashboard`, form thêm website (`/sites/new`, `/sites/add`) và tab Overview của website.
- Phần còn lại là **chỉ local**: đăng nhập, setup, cài đặt tài khoản, user được ủy quyền, kiểm tra cập nhật, file manager, terminal, phpMyAdmin/Adminer, relay của Telegram alert.

## Những chỗ chạy trên mọi request

Các phần này chạy ở mọi trang, kể cả trang chỉ dùng op của `ctl`:

| Chỗ | Đọc gì | Khi chạy từ xa |
|---|---|---|
| `auth()` `server.go:261`, `allowed()` `access.go:307` | file tài khoản, `users.json`, `ctl:site.list` | Hub có hệ thống tài khoản riêng |
| `hostOK` | `panelssl.HostsFile` | Hub có danh sách tên riêng |
| `footer()` `footer.go:61` | `/etc/os-release`, `s.Mon.Machine()` | Sẽ hiện OS, CPU, RAM **của Hub**; phải lấy từ `hello` và `metrics.batch` của node |
| `noticeFor` | `update-check.json` | Phiên bản của node có trong `hello` |
| `serverIP(r.Host)` `serverip.go:9` | UDP dial tìm IP ra ngoài | Sẽ ra IP **của Hub**; dùng ở site header, `/email`, `/email/cf`, panel SSL, `/databases/remote` |

## Trang cần dữ liệu của node (needs-op)

| Trang | Đang đọc local | Nguồn khi chạy từ xa |
|---|---|---|
| `/monitor` | `monitor.Collector` (`/proc`, `metrics.json`), `systemctl` (`monitor.SystemdState`), stat binary PHP-FPM | **Đã có ở GĐ3:** `metrics.batch` mỗi 60 giây, lưu ở Hub (thô 24 giờ, 5 phút 7 ngày, 1 giờ 30 ngày). Trạng thái service: `ctl:services.status` |
| `/dashboard` | như `/monitor`, cộng `ctl:site.list`, `audit.list` | như trên |
| `/sites/new`, `/sites/add` | stat PHP-FPM, `/opt/node/<v>/bin/node`, `os/user.Lookup` | Cần op đọc mới, ví dụ `runtime.list` (phiên bản PHP/Node đã cài) và kiểm tra user trùng ở phía root |
| `/sites/{name}` (Overview) | `/etc/passwd` (`access.Enabled`), SSH thử đăng nhập bằng key của panel (`LoginCheck`) | Cần trả các cờ này trong `site.info`, hoặc thêm op đọc |
| `/sites/{name}/terminal` (trang) | `/etc/passwd` | Như trên; bản thân terminal là GĐ5 |

## Chỉ local

| Nhóm | Lý do |
|---|---|
| `/login`, `/setup`, `/settings*`, `/users*`, `/logout` | Tài khoản và session của chính panel. Hub dùng lại `webauth` với file của Hub |
| `/update`, `/update/check` | Gọi GitHub và đọc log cập nhật local. `ctl:panel.update` thì chạy từ xa được (nhóm `panel`, cần ký) |
| `/uninstall` | `panel.uninstall` thuộc `opLocal` |
| File manager, editor, terminal | SSH/SFTP vào sshd local dưới user của website. Để GĐ5 |
| phpMyAdmin, Adminer (`/databases/pma`, `/_pma/*`, `/_adminer/*`) | Ticket trong RAM và cổng local; op thuộc nhóm `self` |
| `/_notify/*` | Socket Unix của `mpn-notify` |
| `/security/panel-ssl/*` | Chứng chỉ của chính panel trên node. Op chạy từ xa được (nhóm `open`) nhưng UI nằm ở node |

## Các op `ctl` không trang web nào gửi

- `approval.nonce`, `fleet.ops`: chỉ agent gửi (`fleetOnly`).
- `port.sshaddr`: `cmd/mpn/web.go` gửi cho dialer SSH.
- `mail.records`, `db.pmaclean`: không có trang nào dùng.
- `audit.note` nằm trong tập read nhưng có ghi vào audit. Nó thuộc nhóm `self`, nên agent luôn bị từ chối.
- `mail.cfdetect` nằm trong tập read nhưng có truy vấn DNS từ node.

## Đo RAM

Chưa đo. Cần một VPS 1 GB chạy panel, có và không có `mpn-agent`. Unit đặt `MemoryMax=48M` cho agent và `MemoryMax=512M` cho Hub. Sẽ đo khi có máy thật để chạy thử.

## Threat model

Phần mối đe dọa và giới hạn đã nằm trong RFC chính, mục 5.6 (chữ ký chặn được gì và không chặn được gì) và mục 6 (SSH bootstrap). Giai đoạn 0 bổ sung hai điểm:

- Trang chạy từ xa không được dùng `serverIP` hay `footer()` của Hub, vì chúng hiện thông tin của Hub dưới danh nghĩa node. Người xem sẽ tưởng đó là IP hay RAM của node.
- Op đọc từ Hub (`op.read`) không đi qua journal. Op ghi gửi dưới dạng op đọc bị chặn ở **ba** chỗ: Hub (`Hub.Read`), envelope (`Envelope.Check`) và agent (`Agent.read`). Root helper còn kiểm policy thêm một lần.
