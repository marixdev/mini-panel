# Mini Panel — Multi-VPS Hybrid Architecture

> RFC-001 | Trạng thái: Đã duyệt hướng đi, đang triển khai | Phạm vi: Mini Panel V2 | Giai đoạn 1 đã có trong nhánh `feat/fleet-hybrid`

## 1. Mục tiêu

Mở rộng Mini Panel thành hosting control panel đa máy chủ, self-hosted, mã nguồn mở, không phụ thuộc SaaS. Giữ nguyên trải nghiệm quản lý một VPS, vẫn hỗ trợ VPS 1 vCPU/1 GB RAM, và không bắt buộc cài Hub.

Không thuộc phạm vi MVP: Kubernetes, HA cluster, load balancing, billing, provisioning cloud, đồng bộ database đa chủ.

## 2. Quyết định đã chốt

| # | Quyết định |
|---|---|
| Q1 | Hub là binary riêng (`mpn fleet hub`), user `mpn-hub`, DB riêng. Chỉ cài được khi `MemTotal` ≥ 1,8 GiB (gói "2 GB"); thiếu thì từ chối và báo lý do. |
| Q2 | Thao tác nhạy cảm cần **chữ ký duyệt**, tạo trong trình duyệt và được **root helper của node** kiểm tra, không phải Hub. |
| Q3 | Khóa duyệt được bảo vệ theo cách của backup Marix: Argon2id + AES-256-GCM, tham số KDF lưu kèm ciphertext. Marix không làm client ký. |
| Q4 | Thêm server bằng IP + user + mật khẩu (hoặc SSH key). Hub tự SSH vào, cài agent nếu chưa có, rồi kết nối. Bước này cần chữ ký duyệt. |
| Q5 | Luồng dán mã `mpn2.` bằng tay được giữ làm phương án dự phòng (NAT, SSH có 2FA). |
| Q6 | Lệnh từ Hub là chính `ctl.Request` hiện có: dùng lại allowlist, validator và khóa ghi của root helper. |

## 3. Kiến trúc

```mermaid
flowchart TD
    B[Trình duyệt Owner<br/>Argon2id + AES-GCM + Ed25519] -->|HTTPS + 2FA| H[HUB · mpn fleet hub<br/>VPS ≥ 2 GB]
    A1[mpn agent · Server A] -->|WSS + mTLS, gọi ra| H
    A2[mpn agent · Server B] -->|WSS + mTLS, gọi ra| H
    A1 -->|root.sock| R1[mpn root A<br/>policy + trust + kiểm chữ ký]
    W1[mpn web A · local] -->|root.sock| R1
    A2 -->|root.sock| R2[mpn root B]
    R1 --> S1[nginx · PHP · DB · mail]
    R2 --> S2[nginx · PHP · DB · mail]
    V[Khách truy cập] --> S1
    V --> S2
```

| Chế độ | Thành phần | Vai trò |
|---|---|---|
| Standalone | mpn web, mpn root, DB local | Như hiện tại |
| Connected | Standalone + mpn agent | Quản lý local và từ Hub |
| Agent Only | mpn agent, mpn root, DB local, timers | Không có web admin; cài khi Hub thêm server chưa có Mini Panel |
| Hub | mpn fleet hub, Hub DB | Điều phối, xác thực, inventory, monitoring |

Hub không mở kết nối vào node, nên node không phải mở thêm cổng. Hub không nằm trên đường đi của lưu lượng website. Khi Hub offline, nginx, PHP, database, SSL renewal, cron và backup vẫn chạy.

### 3.1 Trên node

```
mpn root (root) ── /run/mpn/root.sock (0660, group mpn-ctl)
   ├── mpn-web   (uid A): mọi op, như hiện tại
   └── mpn-agent (uid B): theo /etc/mpn/fleet-policy.json; op nhạy cảm cần chữ ký
mpn agent (mpn-agent) ── WSS + mTLS outbound; journal /var/lib/mpn-agent/agent.db
```

- Root nhận diện người gọi bằng `SO_PEERCRED`. Khi `-agent-user` trống, hành vi giữ y hệt bản trước.
- Chỉ uid của agent được gửi `job`, `signed`, `approval.nonce` và `fleet.ops`. Web gửi các trường này sẽ bị từ chối.
- Thao tác local và remote đi chung khóa ghi của root, nên không bao giờ chạy chồng lên nhau.

## 4. Chính sách thao tác tại node

File `/etc/mpn/fleet-policy.json` do root sở hữu và chỉ sửa được tại node. Hub không sửa được file này. Mỗi nhóm op có một trong ba mức: **allow** (cho phép), **approve** (cần chữ ký), **local** (chỉ panel của chính node).

| Nhóm | Ví dụ | Mặc định | Mở tối đa |
|---|---|---|---|
| `read` | `site.list`, `site.info`, `*.status`, `backup.list`, `audit.list` | allow | allow |
| `site` | `site.add`, `site.set`, `site.ssl`, `site.cron*`, `site.bg*`, `app.install`, `wp.run`, `backup.create` | allow | allow |
| `secret` | `site.access`, `site.sslcustom`, `mail.boxadd`, `mail.boxpasswd`, `db.passwd`, `db.settings` | approve | allow |
| `outside` | `mail.cfadd`, `cloud.connect`, `cloud.configure`, `cloud.oauth*` | local | allow |
| `destroy` | `site.remove`, `db.remove`, `mail.boxdel`, `mail.domaindel`, `backup.restore`, `services.remove` | approve | allow |
| `open` | `firewall.*`, `security.*`, `db.remote`, `site.vhostset`, `site.panelkey`, `panel.ssl*` | approve | allow |
| `port` | `port.set`, `port.finish`, `port.cancel` | local | **local** |
| `panel` | `panel.update` (`panel.uninstall` luôn local) | approve | allow |
| `self` | `notify.*`, `db.pma*`, `db.adminer*`, `audit.note` | local | **local** |

- `port.*` luôn local, vì bước xác nhận cổng mới cần trình duyệt kết nối thẳng tới node.
- `site.ssl` có kèm Cloudflare token hiện thuộc nhóm `site`. Hub sẽ chặn trường hợp có token cho tới khi tách thành op riêng.
- Mỗi op của root đều có đúng một nhóm. Test `TestEveryOperationHasAGroup` bắt lỗi khi thêm op mới mà quên xếp nhóm.

## 5. Chữ ký duyệt

### 5.1 Khóa

- **Khóa duyệt** là cặp Ed25519 do trình duyệt sinh khi tạo Owner. Hub chỉ lưu `{pubkey, ciphertext, salt 32 B, nonce 12 B, kdf: argon2id, m, t, p}`.
- Argon2id tự hiệu chỉnh để mất khoảng 1 giây, tối thiểu 64 MiB và t=2, giống Marix. Riêng GCM dùng nonce 12 byte, không dùng IV 16 byte như Marix.
- KDF và giải mã chạy trong trình duyệt (`hash-wasm` như Marix; Ed25519 bằng WebCrypto hoặc `@noble/ed25519`). Passphrase không bao giờ tới Hub. Khóa bí mật bị xóa khỏi bộ nhớ sau mỗi lần ký.
- Passphrase duyệt **tách riêng** khỏi mật khẩu đăng nhập Hub.
- **Recovery key**: khóa Ed25519 thứ hai, ghim lên node cùng lúc với khóa Owner. Khóa bí mật chỉ hiển thị một lần. Lệnh `mpn fleet trust-key` tại node là đường cuối nếu mất cả hai.

### 5.2 Trust file

`/etc/mpn/fleet-trust.json`, do root sở hữu, group và other không có quyền ghi. Root kiểm tra quyền file trước khi đọc.

```json
{"version":1,"node":"<node-uuid>","keys":[{"role":"owner","pub":"<base64>"},{"role":"recovery","pub":"<base64>"}]}
```

### 5.3 Thông điệp ký

```
msg = u16len("mpn-approval-v1") ‖ "mpn-approval-v1"
    ‖ u16len(node_id) ‖ node_id
    ‖ u16len(nonce)   ‖ nonce
    ‖ u16len(job_id)  ‖ job_id
    ‖ sha256(request_bytes)
sig = Ed25519(owner_priv, msg)
```

Độ dài đặt trước mỗi phần để hai bộ giá trị khác nhau không thể cho cùng một thông điệp. `key_id` là 16 ký tự hex đầu của `sha256(pubkey)`.

### 5.4 Luồng

```mermaid
sequenceDiagram
    participant U as Trình duyệt
    participant H as Hub
    participant A as Agent (B)
    participant R as Root (B)
    U->>H: Xóa site "shop"
    H->>A: xin nonce
    A->>R: {"op":"approval.nonce"}
    R-->>A: nonce (RAM, 5 phút, dùng 1 lần)
    A-->>H: nonce
    H-->>U: request_bytes, node_id, nonce, khóa đã mã hóa
    Note over U: Hiện nội dung giải từ request_bytes<br/>Nhập passphrase → Argon2id → AES-GCM<br/>Ký Ed25519, xóa khóa khỏi RAM
    U->>H: chữ ký
    H->>A: op.request {signed}
    A->>R: {"signed":{"request":…,"job":…,"approval":{key,nonce,sig}}}
    Note over R: nonce đúng, chưa dùng · khóa trong trust<br/>chữ ký đúng node/job/bytes · policy<br/>→ Argv() → chạy → audit {job, key}
    R-->>A: kết quả
    A-->>H: op.result
    H-->>U: kết quả
```

Root từ chối nếu xảy ra một trong các trường hợp sau, và ghi `fleet.denied` vào audit:

- nonce lạ, đã hết hạn hoặc đã dùng;
- khóa không có trong trust file;
- chữ ký sai, hoặc ký cho node khác, job khác hay chuỗi byte khác;
- request có thêm trường bên ngoài `signed`;
- `signed` lồng trong `signed`;
- job bên trong khác job đã ký;
- op thuộc mức local.

Agent chỉ nhận về thông báo `not allowed`, lý do chi tiết nằm trong log của node.

### 5.5 Operator và thu hồi (giai đoạn 4)

- Operator có khóa duyệt riêng. Owner ký **delegation** `{operator_pubkey, nodes, groups, expires}`, mặc định hết hạn sau 90 ngày. Node chỉ nhận chữ ký Operator khi có delegation hợp lệ đi kèm.
- Owner ký revocation và Hub đẩy xuống node. Hub bị chiếm có thể cố tình không đẩy, nên thời hạn của delegation là giới hạn trên của rủi ro.
- Xoay khóa Owner: khóa mới được ký bằng khóa cũ.

### 5.6 Giới hạn

- **Chặn được:** lộ DB hoặc backup của Hub; Hub bị chiếm khi chưa ai nhập passphrase; Hub tự tạo hoặc tráo lệnh nhạy cảm; process agent bị chiếm.
- **Không chặn được:** kẻ tấn công đang hoạt động trên Hub sửa JS để lấy passphrase ở lần nhập kế tiếp. Có thể giảm nhẹ bằng Subresource Integrity, CSP chặt, cảnh báo khi JS đổi, và `mpn fleet untrust`/`leave` tại node.
- Chữ ký chứng minh ai đã cho phép, nhưng **không che secret**. Secret của nhóm `secret` vẫn đi qua Hub ở dạng rõ: Hub chỉ giữ trong RAM, job chỉ lưu bản đã xóa secret. Nhóm `outside` mặc định local. Mã hóa đầu cuối bằng X25519 của node (khóa được Owner ký) để sau MVP.

## 6. Thêm server

```mermaid
sequenceDiagram
    participant U as Owner
    participant H as Hub
    participant B as Server B
    U->>H: IP, cổng, user, mật khẩu/key (+ chữ ký duyệt)
    H->>B: SSH handshake
    B-->>H: host key
    H-->>U: SHA256 fingerprint, đúng không?
    U->>H: Xác nhận
    H->>B: đăng nhập, preflight (OS, RAM, disk, arch, systemd, sudo, Mini Panel?)
    alt Chưa có Mini Panel
        H->>B: tải release chính thức, B tự kiểm minisign, cài Agent Only
    end
    H->>B: mpn fleet join < stdin (mã mpn2.)
    B->>B: tạo mpn-agent, group mpn-ctl, khóa mTLS, ghim pubkey duyệt, policy mặc định
    B->>H: enroll {secret, CSR}
    H-->>B: cert 90 ngày, node_id
    H->>B: đóng SSH, xóa mật khẩu khỏi RAM
    B->>H: WSS + mTLS, hello {version, ops}
    H-->>U: Server B đã kết nối
```

- **Host key:** Hub hiện fingerprint và đợi Owner xác nhận rồi mới gửi mật khẩu. Không cho bỏ qua bước này.
- **Mật khẩu:** chỉ nằm trong RAM suốt phiên SSH, không ghi DB, log, job hay audit. User sudo không phải root dùng `sudo -S` qua stdin.
- **Giới hạn thử:** tối đa 2 lần sai trên mỗi IP mỗi 10 phút, để fail2ban của B không ban IP của Hub.
- **Cài đặt:** B tự tải release và kiểm chữ ký bằng khóa đã nhúng. Hub không đẩy binary của chính nó.
- **Sau khi kết nối:** Hub không còn mật khẩu và không còn đường SSH. Mọi thao tác đi qua agent và policy.
- **Trust:** Hub ghi khóa duyệt vào B, điều này chấp nhận được vì lúc đó Hub đã cầm mật khẩu root. Bảo đảm "Hub bị chiếm không chạy được op cần ký" chỉ có hiệu lực **sau** khi kết nối xong. `mpn fleet status` trên B in fingerprint của khóa đã ghim để admin so với Hub.
- **Dự phòng:** Owner tạo mã `mpn2.{url, pin SPKI, secret 10 phút, pubkey duyệt, hub_id}`, rồi admin dán vào `sudo mpn fleet join` qua stdin.

## 7. Giao thức, job, journal

- **Envelope:** `{v, type, id, job_id, ttl_ms, req | signed}`. Không có `node_id`, vì danh tính lấy từ cert mTLS. `ttl_ms` là thời hạn tương đối, nên không phụ thuộc đồng hồ. Frame tối đa 256 KB. `hello` báo phiên bản và kết quả `fleet.ops`.
- **Loại message:** `hello`, `op.request`, `op.read`, `op.accepted`, `op.result`, `job.query`, `job.status`, `metrics.batch`, `ping`/`pong`. Heartbeat 15 giây; bỏ lỡ 3 lần thì coi là offline.
- **`op.read`:** một op đọc, không có job và không vào journal, vì hỏi lại cũng không sao. Op ghi gửi dưới dạng `op.read` bị Hub, envelope và agent cùng từ chối.
- **Journal của agent:** ghi `job_id` và fsync trước khi gọi root. Job đã có thì trả kết quả cũ. Khi khởi động lại, agent đối chiếu bằng `{"op":"audit.list","job":…}`. Không thấy trong audit sau timeout của root (20 phút) thì để `unknown`, không retry.
- **Trạng thái job:** `queued → dispatched → accepted → succeeded | failed | unknown`, cộng các nhánh `expired`, `cancelled` (chỉ khi chưa accepted) và `rejected`.
- **Monitoring:** dùng lại `monitor.Collector`, lấy mẫu mỗi 30 giây, gửi batch mỗi 60 giây. Dữ liệu thô giữ 24 giờ, rollup 5 phút giữ 7 ngày, rollup 1 giờ giữ 30 ngày.

## 8. Hub và UI

- Dùng lại `webauth` (2FA, throttle, session) và templates/i18n của V2. Role Owner/Operator/Viewer, cộng quyền theo `(node, group)`.
- Node scope nằm trong URL: `/n/{node}/…`. Khi chuyển node, request cũ bị hủy và form bị reset. Khi offline, hiển thị cache có timestamp và khóa thao tác ghi.
- Hộp thoại ký hiển thị nội dung giải mã từ `request_bytes` và tên node, rồi mới cho nhập passphrase.
- Terminal, file manager và phpMyAdmin bị ẩn ở chế độ remote cho tới giai đoạn 5.
- Telegram notify vẫn tách riêng trong MVP. UI đổi nhãn thành "Cảnh báo Telegram" và "Quản lý nhiều server" để không trùng chữ "hub".

## 9. Lộ trình

| GĐ | Việc | Nghiệm thu | Trạng thái |
|---|---|---|---|
| 0 | Liệt kê các chỗ `web.Server` đọc local không qua `Call`; đo RSS baseline; threat model | Bảng handler → nguồn dữ liệu, số đo | **Bảng xong** ([001-stage0-inventory.md](001-stage0-inventory.md)); chưa đo RAM |
| 1 | `internal/approval`; policy theo uid; `approval.nonce`, `fleet.ops`; `job`/`key` trong audit; cờ `mpn root -agent-user` | Không bật fleet thì test cũ pass; test chữ ký và policy | **Xong** (nhánh `feat/fleet-hybrid`) |
| 2 | `internal/fleet`: kiểm RAM, SSH bootstrap, `mpn fleet join/leave/status/policy/agent`, `mpn fleet hub install/keys/serve/add/code/servers/revoke`, CA, mTLS, WSS, journal, revoke | 2 VM kết nối; test token replay, sai pin, cert revoke, sai host key | **Xong**; đã chạy trên 2 VM Ubuntu 24.04 (Hub 2 GB, máy 1 GB): add qua SSH, join, agent kết nối, từ chối sai host key, revoke ngắt kết nối đang mở, leave, Hub từ chối máy dưới 2 GB. Chưa thử: nhánh cài từ release (release chưa có lệnh fleet), job có chữ ký trên máy thật |
| 3 | Journal, máy trạng thái job, op đọc, monitoring | Kill agent giữa job → `unknown` → đối chiếu được | **Code xong**, test trong tiến trình pass: `op.read` không qua journal; `metrics.batch` lưu ở Hub (thô 24 giờ, 5 phút 7 ngày, 1 giờ 30 ngày); Hub hỏi lại job `unknown` khi agent kết nối; Hub khởi động lại thì job đang dở thành `unknown`/`expired`; bỏ lỡ 3 heartbeat thì ngắt; `mpn fleet hub jobs`. Chưa chạy trên VM |
| 4 | Op ghi; khóa duyệt trên trình duyệt; hộp thoại ký; delegation; UI V2 cho Hub | Lấy DB Hub không chạy được op cần ký; chặn IDOR giữa node. **Beta** | Tạm dừng (chưa chốt cách đưa crypto vào trình duyệt và chỗ chạy UI) |
| 5 | Terminal và file manager remote, bulk job có canary | | Chưa |
| 6 | Installer Agent Only | | Chưa |
| 7 | Migration và clone website | | Chưa |

## 10. Test matrix

- **Linux:** Ubuntu, Debian, AlmaLinux/Rocky/CentOS Stream; amd64/arm64; SELinux, nftables.
- **Unit:** chữ ký (sai khóa, sai node, sai job, tráo bytes, replay nonce), policy, trạng thái job, idempotency.
- **Integration:** parity local/remote, ghi đồng thời local và remote, version skew, migration DB.
- **Security:** node spoofing, cert đã revoke, MITM khi SSH bootstrap, IDOR giữa node, CSRF, chiếm stream, payload lỗi, rò secret.
- **Failure:** Hub crash, agent crash giữa job, mất mạng, đầy đĩa, lệch đồng hồ, message trùng, reconnect storm.
- **Load:** 1/10/50/100 node; website vẫn phục vụ khi Hub offline.

## 11. Definition of Done

- [ ] Standalone cài và nâng cấp như cũ, không mở cổng hay chạy agent ngoài ý muốn.
- [ ] Hub thêm được server chỉ bằng IP, user và mật khẩu, và quản lý ít nhất hai VPS thật.
- [ ] Hosting và timers local vẫn chạy khi Hub offline.
- [ ] Có DB của Hub mà không có passphrase thì không chạy được op cần ký.
- [ ] Job có audit, deadline, idempotency và đối chiếu sau khi khởi động lại.
- [ ] UI V2 desktop và mobile hiển thị đúng node và trạng thái stale.
- [ ] Có benchmark tài nguyên, tài liệu vận hành, backup/restore Hub và security review trước bản stable.
