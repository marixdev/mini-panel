# Mini Panel — Multi-VPS Hybrid Architecture

> RFC-001 | Trạng thái: Đề xuất | Phạm vi: Mini Panel V2 | Chưa triển khai

## 1. Mục tiêu

Mở rộng Mini Panel thành hosting control panel đa máy chủ, self-hosted, mã nguồn mở, không phụ thuộc SaaS. Giữ trải nghiệm quản lý một VPS hiện tại, hỗ trợ VPS 1 vCPU/1 GB RAM và không bắt buộc cài Hub.

Không thuộc phạm vi MVP: Kubernetes, HA cluster, load balancing, billing, provisioning cloud, đồng bộ database đa chủ.

## 2. Kiến trúc Hybrid

```mermaid
flowchart TD
    U[Browser] --> H[Mini Panel Hub]
    H <-->|Outbound mTLS session| A[Node A: Standalone + Agent]
    H <-->|Outbound mTLS session| B[Node B: Agent Only]
    A --> R1[Local root helper]
    B --> R2[Local root helper]
    A --> D1[(Local SQLite)]
    B --> D2[(Local SQLite)]
    H --> D3[(Hub SQLite)]
    L[Local browser] --> A
```

| Chế độ | Thành phần | Vai trò |
|---|---|---|
| Standalone | mpn web, mpn root, local DB | Hoạt động như hiện tại |
| Connected | Standalone + mpn agent | Quản lý local và từ Hub |
| Agent Only | mpn agent, mpn root, local DB, timers | Không mở giao diện web quản trị |
| Hub | mpn hub, Hub DB | Điều phối, xác thực, inventory, monitoring |

Hub có thể chạy trên VPS riêng hoặc cùng VPS Standalone, nhưng không mặc định chạy với root. Agent Only vẫn cần các dịch vụ hosting và scheduler cục bộ; không phải chỉ một tiến trình agent. Hub không phải đường truyền lưu lượng website. Mất Hub không làm dừng nginx, PHP, database, SSL renewal, cron hay backup cục bộ.

## 3. Cơ sở mã nguồn hiện tại

Nguồn tham chiếu: [README](https://github.com/marixdev/mini-panel/blob/main/README.md), [go.mod](https://github.com/marixdev/mini-panel/blob/main/go.mod).

Tận dụng Go, SQLite (modernc.org/sqlite), coder/websocket, x/crypto, pkg/sftp, rclone, cơ chế mpn root qua Unix socket, kiểm tra đầu vào, plan/apply/rollback và xác minh chữ ký cập nhật. README mô tả mpn web chạy không root, database `/var/lib/mpn/mpn.db` và systemd timers. Cần audit handler, quyền socket và schema thực tế trước khi refactor; các đường dẫn mới dưới đây là đề xuất, không phải cấu trúc đã xác minh.

## 4. Nguyên tắc phân lớp

- Domain/service: nghiệp vụ website, database, SSL, backup, security, services; không phụ thuộc HTTP template.
- Local executor: thực thi nghiệp vụ tại node, gọi root helper bằng thao tác có kiểu dữ liệu và allowlist.
- Remote executor: gửi yêu cầu có cấu trúc đến node, không chuyển tiếp shell tùy ý.
- Hub: xác thực người dùng, RBAC, inventory, hàng đợi, audit và tổng hợp dữ liệu.
- UI: dùng ServerContext rõ ràng; local và remote dùng cùng view model khi phù hợp.

Mọi thao tác local và remote phải đi qua cùng service layer và khóa tài nguyên tại node. Không cho Hub truy cập trực tiếp SQLite hoặc Unix socket root của node. Không nhân bản toàn bộ handler HTTP qua reverse proxy.

## 5. Kết nối và enrollment

1. Quản trị viên tạo enrollment token một lần, TTL đề xuất 10 phút, lưu hash tại Hub, giới hạn scope và node dự kiến.
2. Cài Mini Panel theo quy trình hiện có hoặc installer Agent Only trong tương lai. SSH bootstrap nếu có phải xác minh host key và không lưu mật khẩu root.
3. Agent tạo private key tại node, gửi CSR qua HTTPS với token; xác minh danh tính Hub bằng CA/fingerprint được cung cấp qua kênh tin cậy.
4. Hub duyệt enrollment, cấp node UUID và client certificate riêng. Token bị tiêu thụ nguyên tử.
5. Agent mở kết nối WSS outbound qua TLS mutual authentication; Hub kiểm tra certificate, node ID, trạng thái thu hồi và phiên bản giao thức.
6. Heartbeat, capability discovery, inventory snapshot; chỉ cho phép thao tác sau khi node được duyệt.

TLS phải xác minh hai chiều, không dùng InsecureSkipVerify. Khóa riêng lưu ngoài DB, quyền file tối thiểu, rotation tự động trước hết hạn. Hub hỗ trợ revoke, re-enroll và CA rotation có giai đoạn chồng lấn. Reverse proxy nếu terminate mTLS phải được tin cậy, xóa header danh tính từ client và truyền danh tính đã xác thực qua kênh nội bộ bảo vệ; ưu tiên endpoint agent terminate TLS trực tiếp tại Hub.

### Giao thức đề xuất

WebSocket qua mTLS, JSON envelope versioned; giới hạn frame, timeout, concurrency và backpressure. Tách logical stream cho request/response, heartbeat, events; terminal/file stream có quota riêng và có thể dùng kết nối riêng khi cần.

```json
{
  "version": 1,
  "type": "command.request",
  "request_id": "uuid",
  "node_id": "uuid",
  "operation": "site.create",
  "idempotency_key": "uuid",
  "deadline": "2027-01-01T00:00:00Z",
  "payload": {"domain": "example.com"}
}
```

Node xác minh scope, schema, deadline và idempotency; danh tính node lấy từ phiên xác thực, không tin trường node_id tự khai. Payload ví dụ chưa phải schema hoàn chỉnh. Không ghi secret vào log. Reconnect exponential backoff có jitter; heartbeat 15 giây, offline sau 3 lần bỏ lỡ (mặc định đề xuất). Phiên bản giao thức và capability negotiation hỗ trợ rolling upgrade.

## 6. Dữ liệu và nhất quán

Node là nguồn dữ liệu chuẩn cho website, service, database, backup, cấu hình và trạng thái thực thi. Hub giữ inventory/cache và dữ liệu quản trị tập trung; không đồng bộ hai chiều SQLite. Mọi ID tài nguyên tại Hub phải gắn node_id. UI hiển thị last_seen, stale và trạng thái offline; không biến cache thành trạng thái thực.

| Bảng Hub đề xuất | Nội dung |
|---|---|
| nodes | UUID, label, OS, version, capabilities, last_seen, state |
| node_credentials | certificate serial, expiry, revocation |
| enrollments | token hash, expiry, consumed_at |
| users, roles, node_grants | quyền theo node và hành động |
| jobs, job_attempts | trạng thái, request ID, idempotency, deadline |
| inventory_cache | node_id, resource type/id, revision, observed_at |
| metrics_samples | mẫu tổng hợp có retention |
| audit_events | actor, node, action, result, correlation ID |

Node bổ sung execution journal/idempotency records và cấu hình enrollment. Migration có version, backup trước nâng cấp; SQLite WAL khi phù hợp, busy timeout, giới hạn writer và retention. Không đưa mật khẩu, SSH private key hay certificate private key vào bảng inventory/job/audit. Secret cần truyền theo kênh mã hóa, thời gian sống ngắn; nếu phải lưu thì dùng cơ chế mã hóa và quản lý khóa riêng.

## 7. Job lifecycle và xử lý lỗi

`queued → dispatched → running → succeeded / failed / cancelled / unknown`

- Node persist idempotency trước thực thi, khóa theo tài nguyên, trả progress và kết quả có cấu trúc.
- Timeout/mất kết nối không đồng nghĩa thất bại: đánh dấu unknown, truy vấn journal khi reconnect; không tự retry thao tác phá hủy.
- Retry chỉ với thao tác an toàn hoặc idempotent đã kiểm chứng; cancellation là best-effort.
- Tái sử dụng plan/apply/rollback hiện có; thao tác không rollback được phải được đánh dấu và xác nhận riêng.
- Không tự động phát lại lệnh nguy hiểm khi node online trở lại; job có TTL.
- Bulk jobs có giới hạn song song, canary, stop-on-failure và kết quả từng node.

## 8. API Hub đề xuất

| Method | Endpoint | Chức năng |
|---|---|---|
| GET | /api/v1/nodes | Danh sách node theo quyền |
| POST | /api/v1/enrollments | Tạo token enrollment |
| GET | /api/v1/nodes/{id} | Chi tiết node |
| GET | /api/v1/nodes/{id}/metrics | Monitoring |
| GET | /api/v1/nodes/{id}/sites | Danh sách website |
| POST | /api/v1/nodes/{id}/jobs | Tạo tác vụ typed |
| GET | /api/v1/jobs/{id} | Trạng thái tác vụ |
| POST | /api/v1/jobs/{id}/cancel | Yêu cầu hủy |
| POST | /api/v1/nodes/{id}/revoke | Thu hồi node |
| GET | /api/v1/audit | Nhật ký theo quyền |

Endpoint agent riêng cho enrollment và WSS. Kiểm tra RBAC trên mọi request, cả stream và job status; CSRF protection cho cookie session, origin check cho WebSocket, rate limit và pagination. Không cung cấp endpoint generic shell trong MVP.

## 9. Bảo mật và phân quyền

| Role đề xuất | Quyền |
|---|---|
| Owner | Quản trị Hub, enrollment, phân quyền, revoke |
| Operator | Thao tác được cấp trên các node cụ thể |
| Viewer | Chỉ xem inventory/metrics |

Quyền terminal, file write, secret read, reboot, bulk update và destructive actions tách riêng; mặc định deny. MFA cho Hub, re-auth cho thao tác nhạy cảm. Agent chạy user riêng; root helper kiểm tra allowlist, input, peer credentials và scope cục bộ. Audit cả Hub và node; export log ra nơi độc lập nếu cần chống sửa log. Hub bị chiếm vẫn là rủi ro lớn: node-side policy, giới hạn quyền, revoke cục bộ và tách nhóm trust giúp giảm blast radius nhưng không loại bỏ hoàn toàn. Terminal tương tác nếu triển khai phải là quyền riêng, user không root mặc định, không đi vòng root helper; không log nội dung chứa secret mặc định.

## 10. Giao diện Mini Panel V2

Giữ hệ màu, menu và bố cục V2 hiện tại. Standalone không hiển thị server switcher nếu chưa bật Multi-VPS. Hub bổ sung Servers, All Servers Overview, Jobs, Audit và Node Access. Thanh ngang cố định trên desktop/mobile; switcher hiển thị tên node, trạng thái, tìm kiếm và nhóm. Mỗi trang quản trị có server scope rõ ràng trong URL và header, không chỉ lưu trong session/global variable. Khi chuyển node, hủy request cũ, reset selection và không tái sử dụng form destructive. All Servers chỉ tổng hợp và cho phép bulk action có xác nhận rõ node đích. Offline: hiển thị cache có timestamp, khóa thao tác ghi mặc định. Giữ local login độc lập; không mặc định chia sẻ cookie hoặc mật khẩu giữa Hub và node.

## 11. Monitoring và hiệu năng

Lấy mẫu CPU/RAM/disk/network/service mỗi 30–60 giây, heartbeat riêng; gửi delta hoặc batch, không gửi toàn bộ lịch sử liên tục. Retention đề xuất: mẫu chi tiết 24 giờ, rollup 5 phút trong 7 ngày, rollup 1 giờ trong 30 ngày. Giới hạn kích thước DB và purge định kỳ. Ví dụ 100 node, 30 giây/mẫu: 288.000 mẫu/ngày trước rollup; đo dung lượng thật và tốc độ ghi.

Ngân sách thử nghiệm, không phải kết quả đo: Agent tăng RSS idle <= 20 MB; Hub 10 node <= 100 MB, 100 node <= 300 MB; Standalone không tăng RSS đáng kể khi tắt tính năng. Đo RSS/PSS, CPU idle, disk I/O, bandwidth, p95 API và thời gian reconnect trên VPS thực tế. Không đưa rclone vào build Hub/Agent nếu không cần; đánh giá build tag theo dependency thực tế.

## 12. Cấu trúc code đề xuất

```text
cmd/mpn/                 # CLI hiện có + hub/agent
internal/
  fleet/
    protocol/            # envelope, version, capability
    enrollment/          # token, CSR, identity
    hub/                 # registry, dispatcher, API
    agent/               # connection, journal, executor
    jobs/                # state machine, idempotency
    authz/               # policy, grants
    metrics/             # collection, rollup
  web/                   # UI hiện tại + server scope
  ...                    # service/domain hiện có
```

Giữ một repository trước; chỉ tách module khi có nhu cầu tái sử dụng thực tế. Tránh import cycle, tránh duplicate logic. CLI dự kiến: `mpn hub`, `mpn agent`, `mpn agent join`, `mpn agent leave`, `mpn hub servers`. Token nhập qua stdin/file bảo vệ thay vì argument dễ lộ. Installer và systemd unit mới là opt-in; không thay đổi cài đặt Standalone mặc định.

## 13. Lộ trình và cổng nghiệm thu

| Giai đoạn | Deliverable | Điều kiện hoàn thành |
|---|---|---|
| 0 | Audit code, ADR, threat model, baseline | Xác định service boundaries, root operations, schema, RSS |
| 1 | Service abstraction + ServerContext | Regression tests Standalone pass; không thay đổi mặc định |
| 2 | Hub + enrollment + agent transport | 2 node kết nối, revoke, reconnect, mTLS negative tests |
| 3 | Inventory + monitoring + UI | Switch node an toàn, offline/stale đúng, RBAC read-only |
| 4 | Typed remote jobs | Website/service operations có journal, rollback, audit |
| 5 | File/SFTP, terminal, backup, bulk update | Stream isolation, quota, canary, quyền riêng |
| 6 | Agent Only installer | Không mở web admin; local timers và hosting hoạt động offline |
| 7 | Migration/clone + Marix/Benix | Kiểm thử restore, DNS cutover, tương thích API |

MVP phát hành beta sau giai đoạn 4; ưu tiên website/service cơ bản, chưa bắt buộc terminal hay migration. Ước lượng sơ bộ 8–16 tuần cho phạm vi lõi đến mở rộng ban đầu, phụ thuộc audit, nhân lực và security review; không cam kết lịch trước khi chia task.

## 14. Test matrix và release

- Linux: Ubuntu, Debian, AlmaLinux/Rocky/CentOS Stream theo danh sách hỗ trợ hiện tại; amd64/arm64. Kiểm thử SELinux và nftables.
- Unit: RBAC, token TTL/replay, protocol, job state, idempotency, input validation.
- Integration: local/remote parity, concurrent local/remote mutation, rollback, version skew, DB migration.
- Security: node spoofing, revoked cert, MITM, cross-node IDOR, CSRF, stream hijack, malformed payload, secret leakage.
- Failure: Hub crash, agent crash giữa job, mất mạng, disk full, clock skew, duplicate message, slow consumer, reconnect storm.
- Load: 1/10/50/100 nodes; đo tài nguyên, retention và p95. Kiểm thử website vẫn phục vụ khi Hub offline.
- CI: gofmt, vet, go test, race tests phù hợp, govulncheck; signed artifacts và checksum như cơ chế hiện tại. Staging VPS trước beta; canary upgrade, backup DB, rollback có kiểm tra tương thích schema.

## 15. Migration website và tích hợp hệ sinh thái (sau MVP)

Migration: preflight phiên bản runtime, dung lượng, quyền, DNS, certificate; backup nhất quán và manifest xác minh; truyền trực tiếp node-to-node qua kênh xác thực nếu khả thi; restore staging, kiểm thử, cutover DNS, rollback plan. Không xóa nguồn tự động. Database có thể cần maintenance window hoặc cơ chế đồng bộ riêng; không hứa zero downtime.

Marix: deep link/import inventory có cấp quyền, không đưa password/token vào URL. Benix: chạy binary đã xác minh trên node, nhận JSON có version, giới hạn tài nguyên, không chạy benchmark nặng trên production nếu chưa xác nhận. Không bắt buộc cài hai sản phẩm này để Hub hoạt động.

## 16. Rủi ro và quyết định cần chốt

| Rủi ro | Giảm thiểu |
|---|---|
| Hub bị xâm nhập | MFA, node policy, quyền tối thiểu, revoke, audit |
| Thao tác nhầm node | URL scope, server badge, xác nhận node đích |
| Job thực thi hai lần | Journal, idempotency, reconcile unknown |
| Version không tương thích | Capability negotiation, canary, compatibility window |
| Tăng RAM/binary | Build profile, lazy loading, đo baseline |
| Phình scope | MVP giới hạn, Agent Only và migration sau |

ADR cần duyệt: transport WSS/mTLS; mô hình CA và rotation; scope local policy; Hub co-location; schema retention; hỗ trợ một Hub/node trong MVP; build profile và quy trình phục hồi Hub. Các mặc định trong RFC là đề xuất, không phải quyết định đã được chủ dự án phê duyệt.

## 17. Definition of Done

- [ ] Standalone cài đặt/nâng cấp như cũ, không mở port hay chạy agent ngoài ý muốn.
- [ ] Hub quản lý ít nhất hai VPS thật qua kết nối outbound xác thực hai chiều.
- [ ] Local hosting và timers hoạt động khi Hub offline.
- [ ] Không thể truy cập node ngoài quyền, token replay và certificate revoked bị từ chối.
- [ ] Job có audit, deadline, idempotency, reconcile và rollback phù hợp.
- [ ] UI V2 desktop/mobile hiển thị đúng node và stale state.
- [ ] Có benchmark tài nguyên, tài liệu vận hành, backup/restore Hub và security review trước stable.

**Kết luận:** Giữ Mini Panel Standalone làm nền tảng; bổ sung Connected Mode trước, Hub điều phối và Agent Only sau. Không biến Multi-VPS thành dependency bắt buộc. RFC dựa trên README/go.mod đã đọc, chưa audit toàn bộ source hoặc kiểm thử thực tế; cần xác nhận các giả định ở giai đoạn 0 trước khi viết code.
