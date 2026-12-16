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
- Terminal, file manager và phpMyAdmin bị ẩn ở chế độ remote cho tới giai đoạn 5. phpMyAdmin/Adminer vẫn chỉ local; trình quản lý DB chạy remote là B5 (mục 12).
- Telegram notify vẫn tách riêng trong MVP. UI đổi nhãn thành "Cảnh báo Telegram" và "Quản lý nhiều server" để không trùng chữ "hub".

## 9. Lộ trình

| GĐ | Việc | Nghiệm thu | Trạng thái |
|---|---|---|---|
| 0 | Liệt kê các chỗ `web.Server` đọc local không qua `Call`; đo RSS baseline; threat model | Bảng handler → nguồn dữ liệu, số đo | **Bảng xong** (Phụ lục A); chưa đo RAM |
| 1 | `internal/approval`; policy theo uid; `approval.nonce`, `fleet.ops`; `job`/`key` trong audit; cờ `mpn root -agent-user` | Không bật fleet thì test cũ pass; test chữ ký và policy | **Xong** (nhánh `feat/fleet-hybrid`) |
| 2 | `internal/fleet`: kiểm RAM, SSH bootstrap, `mpn fleet join/leave/status/policy/agent`, `mpn fleet hub install/keys/serve/add/code/servers/revoke`, CA, mTLS, WSS, journal, revoke | 2 VM kết nối; test token replay, sai pin, cert revoke, sai host key | **Xong**; đã chạy trên 2 VM Ubuntu 24.04 (Hub 2 GB, máy 1 GB): add qua SSH, join, agent kết nối, từ chối sai host key, revoke ngắt kết nối đang mở, leave, Hub từ chối máy dưới 2 GB. Chưa thử: nhánh cài từ release (release chưa có lệnh fleet), job có chữ ký trên máy thật |
| 3 | Journal, máy trạng thái job, op đọc, monitoring | Kill agent giữa job → `unknown` → đối chiếu được | **Code xong**, test trong tiến trình pass: `op.read` không qua journal; `metrics.batch` lưu ở Hub (thô 24 giờ, 5 phút 7 ngày, 1 giờ 30 ngày); Hub hỏi lại job `unknown` khi agent kết nối; Hub khởi động lại thì job đang dở thành `unknown`/`expired`; bỏ lỡ 3 heartbeat thì ngắt; `mpn fleet hub jobs`. Chưa chạy trên VM |
| 4 | Op ghi; khóa duyệt trên trình duyệt; hộp thoại ký; delegation; UI V2 cho Hub | Lấy DB Hub không chạy được op cần ký; chặn IDOR giữa node. **Beta** | **Lõi Beta xong** (`internal/hubweb`, cổng riêng `-web :2621`): đăng nhập + 2FA, danh sách server, trang node, op đọc/ghi, hộp thoại ký, lịch sử job, test IDOR. Còn: delegation Operator, UI V2 đầy đủ (mục 12, B2). Chưa thử trong trình duyệt thật và trên VM |
| 5 | Terminal, file manager và trình quản lý DB remote (phiên đã ký, mục 12, B5), bulk job có canary | | Chưa |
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

## 12. Backlog

Việc đã bàn nhưng chưa làm, cập nhật 2026-12-10. B1, B4, B5 và B6 chạy được trên panel đơn lẻ, không cần fleet. Chúng nằm ở đây vì fleet dùng lại chúng hoặc bị chúng ảnh hưởng.

| # | Việc | Chỗ | Cỡ |
|---|---|---|---|
| B1 | Panel đứng sau Cloudflare Tunnel / reverse proxy | Bản vá trên `feat/ui-v2` | Nhỏ |
| B2 | Giai đoạn 4: UI Hub, ký trong trình duyệt | `feat/fleet-hybrid` | Lớn |
| B3 | Giai đoạn 3: chạy thử trên VM | `feat/fleet-hybrid` | Nhỏ |
| B4 | Giới hạn tài nguyên theo site (hosting plans) | Panel đơn lẻ trước, "gói" ở Hub sau GĐ4 | Lớn |
| B5 | Trình quản lý DB viết bằng Go | Panel đơn lẻ trước, remote ở GĐ5 | Lớn |
| B6 | ARI (RFC 9773) cho `internal/acme` | Panel đơn lẻ | Nhỏ |

### B1. Panel sau Cloudflare Tunnel / reverse proxy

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

**Liên quan fleet:** Hub có thể chạy sau tunnel, và mục 3 áp dụng nguyên cho Hub.

### B2. Giai đoạn 4

**Cập nhật 2026-12-12:** đã chọn hash-wasm 4.13.0 (`argon2.umd.min.js`, integrity npm khớp), cổng HTTPS riêng, phạm vi lõi Beta. Mã ở `internal/hubweb`; tài khoản Owner tạo bằng `mpn fleet hub user` (không có trang tạo tài khoản, nên không ai chiếm được Hub trống bằng cách vào trước). Script ký (`assets/signing.js`) chạy được trong Node, và test kiểm chữ ký của nó bằng chính `approval.Trust.Verify`. Chưa làm: delegation Operator, mã hóa đầu cuối cho nhóm `secret`.

Tạm dừng ngày 2026-12-10. Cần chốt trước khi làm:
1. **Crypto trong trình duyệt:** hash-wasm `argon2.umd.min.js` (4.13.0, 30 KB, MIT, integrity npm `sha512-GrWl7wsV…` đã kiểm) cộng WebCrypto (AES-GCM, Ed25519). Phương án khác: Go WebAssembly (~2,7 MB, ~800 KB gzip). Nghiêng về hash-wasm.
2. **Nơi chạy UI Hub:** cổng HTTPS riêng do `mpn fleet hub serve` mở, hay gắn vào mpn-web local. Nghiêng về cổng riêng (không phải nới quyền giữa `mpn-web` và `mpn-hub`).
3. **Phạm vi:** lõi Beta (đăng nhập + 2FA, danh sách server, trang server, op đọc/ghi, hộp thoại ký, lịch sử job, test IDOR) trước; delegation Operator để sau.

Dữ liệu đầu vào: Phụ lục A. Không dùng `serverIP` và `footer()` của Hub cho trang node.

### B3. Giai đoạn 3 trên VM

**Đã chạy 2026-12-12** trên 2 VM Ubuntu 24.04 (Hub 2 GB, node 1 GB): `metrics.batch` đến Hub (mẫu thô, rollup 5 phút và 1 giờ, thông tin máy hiện trên trang node). Kill `-9` agent giữa `backup.create` 600 MB: job thành `unknown` sau 0,1 s, agent tự khởi động lại sau 5 s, job thành `succeeded` sau 37 s, đúng 1 bản sao lưu và 1 mục audit (không chạy lại). RSS: `mpn-agent` 36 MB, `mpn-hub` 72 MB. Lần chạy đầu lộ một lỗi: Hub chỉ hỏi job `unknown` lúc agent kết nối, nên job còn chạy lúc đó kẹt `unknown` mãi; nay Hub hỏi lại mỗi 30 giây và agent đối chiếu nhật ký mỗi lần được hỏi.

Trước đó: code xong (commit 9c6e531), chưa chạy trên máy thật. Kiểm: `metrics.batch` đến Hub, kill `mpn-agent` giữa một job dài (vd `backup.create`), rồi khởi động lại agent → job từ `unknown` thành `succeeded`, không chạy lại. Đo RSS của `mpn-agent` và `mpn-hub` trên VPS 1 GB (phần còn thiếu của giai đoạn 0).

### B4. Giới hạn tài nguyên (hosting plans)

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

**Thứ tự:** (1) CPU/RAM cho Node/Python/nền + `limit_rate`; (2) PHP qua pool, đo đĩa và cảnh báo; (3) thực thi quota. Op mới xếp vào nhóm `site` của policy (mục 4). "Gói" định nghĩa ở Hub và áp xuống node làm sau giai đoạn 4.

**Tiến độ (2026-12-12):** bước 1 xong: `CPUQuota` cho app Node/Python (`site set -cpu`) và service nền (cột CPU), `limit_rate` (`site set -rate`). Bước 2 xong một phần: số PHP worker theo site (`site set -php-children`, tức `pm.max_children`), hạn mức đĩa theo site (`site set -disk`; đo mỗi giờ, cảnh báo Telegram khi vượt, không chặn). `memory_limit` và `request_terminate_timeout` đã có sẵn trong cài đặt PHP. 

**Tiến độ (2026-12-17):** xong thêm số DB theo site (`site set -max-dbs`, chặn khi tạo DB thứ N+1) và dung lượng DB theo site (`site set -db-size`; đo mỗi giờ qua `dbadmin`, cảnh báo Telegram khi vượt, không chặn, không có quota phía MariaDB). Đã thử các form Overview mới trên một VM Linode tạm (đã xóa): lưu đúng giá trị, giá trị ngoài khoảng bị từ chối (400) kèm thông báo và giữ nguyên giá trị cũ, giới hạn số DB được thực thi. Form web từ chối `max_dbs=0` cho khớp thông báo (để trống hoặc 1–100); CLI và `ctl` vẫn dùng `0` để bỏ giới hạn. Chưa làm: inode, traffic theo tháng, thực thi quota, "gói" ở Hub.

### B5. Trình quản lý DB bằng Go

phpMyAdmin và Adminer vẫn là tùy chọn cài.

**Lợi ích:** máy không có PHP không phải cài PHP chỉ để quản lý DB (tiết kiệm 30–60 MB của một pool). Dùng lại user DB tạm (`internal/dbadmin/temp.go`). Chạy từ xa qua agent được, còn phpMyAdmin/Adminer thì chỉ local (Phụ lục A).

**MVP:** MySQL/MariaDB và PostgreSQL; xem bảng, phân trang, sửa/xóa dòng, chạy SQL, import/export qua `mysqldump`/`pg_dump`.

**Thiết kế:** làm theo dạng op/API ngay từ đầu, không gắn chặt vào trang HTML. Kết quả phân trang để vừa khung 256 KB (mục 7).

**Chế độ fleet:** ký từng câu SQL thì không dùng nổi. Cần kiểu duyệt mới: ký một lần cho một phiên, giới hạn theo DB và thời gian (vd 30 phút). Làm ở giai đoạn 5, chung với terminal và file manager, dùng chung cơ chế phiên đã ký.

**Lưu ý:** driver MySQL và pgx làm binary nặng thêm vài MB.

### B6. ARI cho `internal/acme`

**Kết luận đã chốt:** không thay `internal/acme` bằng nginx-acme (`ngx_http_acme_module`). Lý do:
- Module không có dns-01; `internal/acme` có (Cloudflare), là đường duy nhất cho máy sau NAT/tunnel và cho wildcard.
- Chứng chỉ nằm trong shared memory của nginx; `state_path` không có định dạng được tài liệu hóa. Mail (Postfix/Dovecot), trang Security, Telegram alert và `site ssl-info` cần file chứng chỉ.
- Không có hook khi gia hạn; lỗi chỉ nằm trong error log của nginx.
- Fleet: node phải báo trạng thái chứng chỉ cho Hub qua op đọc (`site.sslinfo`), việc này chỉ làm được khi Mini Panel tự làm ACME.

**Việc cần làm:** lấy phần tốt của nginx-acme, thêm ARI (RFC 9773) vào timer gia hạn hiện có, để CA báo thời điểm nên gia hạn thay vì chỉ dựa vào số ngày còn lại.

Nguồn: [ngx_http_acme_module](https://nginx.org/en/docs/http/ngx_http_acme_module.html), [nginx-acme README](https://github.com/nginx/nginx-acme/blob/main/README.md), [NGINX blog](https://blog.nginx.org/blog/native-support-for-acme-protocol).

## Phụ lục A. Giai đoạn 0: handler của panel đọc dữ liệu từ đâu

Lập từ nhánh `feat/fleet-hybrid`, ngày 2026-12-10. Câu hỏi: khi Hub điều khiển một node từ xa, trang nào của panel chạy được chỉ bằng `ctl.Request` gửi qua agent, và trang nào đang đọc thẳng dữ liệu của máy đang chạy panel.

### Kết luận

- **`internal/web` không đọc database.** Không file nào import `internal/store` hay `database/sql`. Mọi dữ liệu website, audit, backup, cron, mail đều đi qua `Server.Call` (`internal/web/server.go:34`), tức là qua `ctl.Request`.
- Trong khoảng 190 route, khoảng 150 route chỉ dùng op của `ctl`, nên chạy từ xa được nguyên trạng.
- **4 nhóm trang cần dữ liệu riêng của node:** `/monitor`, `/dashboard`, form thêm website (`/sites/new`, `/sites/add`) và tab Overview của website.
- Phần còn lại là **chỉ local**: đăng nhập, setup, cài đặt tài khoản, user được ủy quyền, kiểm tra cập nhật, file manager, terminal, phpMyAdmin/Adminer, relay của Telegram alert.

### Những chỗ chạy trên mọi request

| Chỗ | Đọc gì | Khi chạy từ xa |
|---|---|---|
| `auth()` `server.go:261`, `allowed()` `access.go:307` | file tài khoản, `users.json`, `ctl:site.list` | Hub có hệ thống tài khoản riêng |
| `hostOK` | `panelssl.HostsFile` | Hub có danh sách tên riêng |
| `footer()` `footer.go:61` | `/etc/os-release`, `s.Mon.Machine()` | Sẽ hiện OS, CPU, RAM **của Hub**; phải lấy từ `hello` và `metrics.batch` của node |
| `noticeFor` | `update-check.json` | Phiên bản của node có trong `hello` |
| `serverIP(r.Host)` `serverip.go:9` | UDP dial tìm IP ra ngoài | Sẽ ra IP **của Hub**; dùng ở site header, `/email`, `/email/cf`, panel SSL, `/databases/remote` |

### Trang cần dữ liệu của node

| Trang | Đang đọc local | Nguồn khi chạy từ xa |
|---|---|---|
| `/monitor` | `monitor.Collector` (`/proc`, `metrics.json`), `systemctl`, stat binary PHP-FPM | **Đã có ở GĐ3:** `metrics.batch`. Trạng thái service: `ctl:services.status` |
| `/dashboard` | như `/monitor`, cộng `ctl:site.list`, `audit.list` | như trên |
| `/sites/new`, `/sites/add` | stat PHP-FPM, `/opt/node/<v>/bin/node`, `os/user.Lookup` | Cần op đọc mới, ví dụ `runtime.list`, và kiểm tra user trùng ở phía root |
| `/sites/{name}` (Overview) | `/etc/passwd` (`access.Enabled`), SSH thử bằng key của panel (`LoginCheck`) | Trả các cờ này trong `site.info`, hoặc thêm op đọc |
| `/sites/{name}/terminal` (trang) | `/etc/passwd` | Như trên; bản thân terminal là GĐ5 |

### Chỉ local

| Nhóm | Lý do |
|---|---|
| `/login`, `/setup`, `/settings*`, `/users*`, `/logout` | Tài khoản và session của chính panel. Hub dùng lại `webauth` với file của Hub |
| `/update`, `/update/check` | Gọi GitHub và đọc log cập nhật local. `ctl:panel.update` thì chạy từ xa được (nhóm `panel`, cần ký) |
| `/uninstall` | `panel.uninstall` thuộc `opLocal` |
| File manager, editor, terminal | SSH/SFTP vào sshd local dưới user của website. Để GĐ5 |
| phpMyAdmin, Adminer | Ticket trong RAM và cổng local; op thuộc nhóm `self`. Thay thế remote: B5 |
| `/_notify/*` | Socket Unix của `mpn-notify` |
| `/security/panel-ssl/*` | Chứng chỉ của chính panel trên node. Op chạy từ xa được (nhóm `open`) nhưng UI nằm ở node |

### Op `ctl` không trang web nào gửi

- `approval.nonce`, `fleet.ops`: chỉ agent gửi (`fleetOnly`).
- `port.sshaddr`: `cmd/mpn/web.go` gửi cho dialer SSH.
- `mail.records`, `db.pmaclean`: không có trang nào dùng.
- `audit.note` nằm trong tập read nhưng có ghi vào audit. Nó thuộc nhóm `self`, nên agent luôn bị từ chối.
- `mail.cfdetect` nằm trong tập read nhưng có truy vấn DNS từ node.

### Đo RAM và threat model

- Chưa đo RAM (B3). Unit đặt `MemoryMax=48M` cho agent và `MemoryMax=512M` cho Hub.
- Threat model nằm ở mục 5.6 và mục 6. Giai đoạn 0 bổ sung hai điểm:
  - Trang chạy từ xa không được dùng `serverIP` hay `footer()` của Hub, vì chúng hiện thông tin của Hub dưới danh nghĩa node.
  - `op.read` không đi qua journal. Op ghi gửi dưới dạng op đọc bị chặn ở ba chỗ: `Hub.Read`, `Envelope.Check`, `Agent.read`. Root helper còn kiểm policy thêm một lần.
