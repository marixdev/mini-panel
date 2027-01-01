<p align="center"><img src="../logo.svg" alt="Mini Panel" width="72"></p>

<h1 align="center">Mini Panel</h1>

<p align="center">
Go로 작성된 작은 VPS용 경량 호스팅 제어판입니다. 바이너리 하나로 동작하며 1 vCPU / 256 MiB RAM 환경에서도 잘 돌아갑니다.<br>
<a href="https://mpanel.biz">mpanel.biz</a> · <a href="https://mpanel.biz/install/">설치</a> · <a href="https://github.com/marixdev/mini-panel/releases">릴리스</a> · <a href="https://demo.mpanel.biz">데모</a> · <a href="https://t.me/minipanelbiz">Telegram</a>
</p>

<p align="center"><a href="../README.md">English</a> · <a href="README.vi.md">Tiếng Việt</a> · <a href="README.zh.md">简体中文</a> · <a href="README.ja.md">日本語</a> · <b>한국어</b> · <a href="README.de.md">Deutsch</a> · <a href="README.fr.md">Français</a> · <a href="README.es.md">Español</a> · <a href="README.pt.md">Português (Brasil)</a> · <a href="README.id.md">Bahasa Indonesia</a> · <a href="README.ru.md">Русский</a> · <a href="README.tr.md">Türkçe</a> · <a href="README.th.md">ไทย</a> · <a href="README.fil.md">Filipino</a></p>

---

## 설치

root 계정으로 VPS에 로그인한 뒤 다음 명령을 실행합니다.

```sh
curl -fsSL https://mpanel.biz/install.sh | sh
```

설치 프로그램은 SHA256SUMS의 minisign 서명 및 체크섬을 확인합니다. PHP, Node.js 및 DB는 선택 사항입니다.

모든 계열에서 Nginx 1.30.9. PageSpeed는 Debian/Ubuntu, EL 및 전체 메모리 프로필(명목 512 MiB 이상)의 Alpine amd64/arm64에서 제공, ModSecurity는 선택. SELinux enforcing 유지.

설치가 끝나면 출력되는 설정 링크 (`https://<IP>:2610/setup?t=…`)를 열어 관리자 계정을 만듭니다. 이 링크에는 일회용 키가 포함되어 있으며, 계정이 만들어질 때까지 유효합니다. `mpn web setup-link`를 실행하면 다시 확인할 수 있습니다.

옵션: `MPN_VERSION=1.0.2`를 지정하면 특정 버전을 설치하고, `MPN_PANEL_PORT=2610`을 지정하면 패널 포트를 변경합니다.

**지원 운영체제:** Ubuntu 22.04, 24.04, 26.04, Debian 12, 13, AlmaLinux, Rocky Linux, CentOS Stream 9, 10 (x86_64 또는 arm64(aarch64)). RHEL 계열에서는 SELinux를 계속 켜 두고 firewalld는 끕니다 (방화벽은 패널이 nftables로 관리합니다).


## 1.5.0 지원 및 제한

- 최소 RAM 256 MiB, 512 MiB 권장. 256 MiB에서는 정적 사이트, 리버스 프록시, PHP, SQLite CLI를 제공하며 DB 관리, 무거운 서비스와 백그라운드 앱은 숨깁니다. 128 MiB는 공식 지원하지 않습니다.
- Alpine Linux 3.25(amd64/arm64)는 OpenRC 및 musl 네이티브 패키지를 사용합니다. 패널 HTTPS 2610 고정, 웹 공개(80/443)는 기본 활성화, SSH/SFTP는 별도입니다. Alpine에는 MySQL이 없으며 전체 프로필에서 MariaDB, PostgreSQL, Valkey(Redis 프로토콜)를 제공합니다.
- systemd RAM 감지 오류를 수정하여 개별 프로세스 제한 때문에 기능이 숨겨지지 않도록 했습니다.
- 모든 계열에서 Nginx 1.30.9. PageSpeed는 Debian/Ubuntu, EL 및 전체 메모리 프로필(명목 512 MiB 이상)의 Alpine amd64/arm64에서 제공, ModSecurity는 선택. SELinux enforcing 유지.
- PHP 5.6, 7.0–7.4, 8.0–8.5 및 Node.js 18/20/22/24/26. 구버전은 호환성 전용. 사이트 개요 → PHP 확장에서 사이트별 전환. 호환되는 ionCube는 준비되며 활성화 전까지 꺼져 있습니다. 내장 또는 미지원 모듈은 전환할 수 없습니다.
- SQLite는 선택 사항이며 데몬이 없습니다. 서비스에서 설치한 뒤 전체 프로필의 사이트 → 데이터베이스에서 웹 루트 외부의 전용 파일 생성·삭제·관리. 행/테이블 편집 및 JSON, CSV, 리터럴 SQL INSERT 가져오기/내보내기(가져오기당 100행 / 64 KiB, 페이지별 내보내기). 임의 SQL·전체 덤프 복원 불가; 전체 복구에는 서명 백업 사용.
- 계정 설정에서 로그인만 TOTP 또는 선택한 민감 작업 보호를 설정·변경합니다. 사이트 재생성 시 위임 권한은 승계되지 않습니다. raw nginx 설정은 전역 관리자 전용이며 DB 브라우저 티켓에는 범위와 만료 시간이 있습니다.
- 백업에 WAL 일관성 SQLite 스냅샷이 포함되며 기존 ID를 덮어쓰지 않고 복원합니다. Alpine DNS Agent는 별도 OpenRC 서비스로 실행; 권한 DNS는 TCP/UDP 53 필요.

- Alpine 3.25: curl이 없으면 `apk add curl`을 실행하세요. 웹사이트는 기본적으로 IPv4 및 IPv6(80/443)에 공개됩니다. 공급자 방화벽에서 해당 포트를 허용하세요. 패널 포트는 2610으로 고정됩니다. 업데이트 전 백업하세요. 바이너리 롤백은 전체 데이터 복원이 아닙니다. Alpine에서도 업데이트 페이지 또는 `mpn uninstall`로 Mini Panel을 제거할 수 있으며, 웹사이트를 먼저 백업할 수 있습니다. 제거 전에 이메일과 DNS는 별도로 내보내세요.
- systemd 백그라운드 서비스, 원시 vHost 및 systemd 로그 안내는 Debian/Ubuntu 및 EL용이며 Alpine에는 적용되지 않습니다. Alpine에서 제공되는 웹사이트 로그를 사용하세요. 원시 vHost 편집은 전역 관리자만 가능합니다.
- Alpine 전체 메모리 프로필(정격 512 MiB 이상)은 Nginx 또는 Apache 하이브리드 및 네이티브 또는 소스 빌드 PHP로 WordPress 관리자와 원클릭 PHP 앱을 지원합니다(최소 요구 사항: WordPress ≥7.4; Laravel/Yii ≥8.2; CodeIgniter/CakePHP ≥8.1; phpBB ≥7.2). PHP 8.1/8.2는 필요 시 검증된 intl 모듈을 사용합니다. Composer에는 1 GiB를 권장합니다. 구형 PHP는 호환성용이며 종속성 보안 검사를 건너뛰지 않습니다. SSH/SFTP는 사이트별로 활성화합니다.

[ionCube](https://github.com/marixdev/mini-panel/blob/main/docs/ioncube-compatibility.md)


## 기능

- **웹사이트:** PHP 5.6 및 7.0~8.5 (사이트마다 PHP-FPM 풀 하나), Node.js 18~24, Python, 정적 사이트, 리버스 프록시. 각 사이트에는 전용 시스템 계정, 도메인, SSH/SFTP, 파일 관리자, 웹 터미널, cron, 로그, 편집 가능한 vHost가 있습니다 (로드 전에 `nginx -t`로 검사합니다).
- **앱 설치기:** WordPress, Laravel, CodeIgniter 4, CakePHP, Yii 2, 그리고 WordPress 관리자 (업데이트, 플러그인, 테마).
- **SSL:** DNS 확인을 먼저 수행하는 Let's Encrypt와 자동 갱신, 사용자 지정 인증서, CSR 생성. 패널 자체의 인증서도 있습니다.
- **데이터베이스:** MariaDB 또는 MySQL, 데이터베이스마다 사용자 한 명, 임시 계정으로 로그인하는 phpMyAdmin.
- **이메일** (기본적으로 꺼져 있음): Postfix, Dovecot, OpenDKIM. 도메인, 메일박스, 별칭은 각 웹사이트 안에서 관리하며, Cloudflare에 바로 추가할 수 있는 MX/SPF/DKIM/DMARC 레코드를 제공합니다. [mpn-mail](https://github.com/marixdev/mpn-mail) 웹메일은 아무도 사용하지 않을 때 종료됩니다.

  **웹사이트 → 이메일**을 엽니다. 새 메일박스 양식에는 생성된 비밀번호가 미리 채워져 있으며, 원하는 값으로 바꿀 수 있습니다. 한 번에 최대 50개의 메일박스를 만들려면 UTF-8 CSV, Excel `.xlsx` 통합 문서, 또는 UTF-8 TXT 파일(최대 256 KiB)을 업로드합니다. CSV와 Excel의 첫 번째 워크시트는 `address,password,quota_mb` 순서를 사용합니다. TXT는 한 줄에 주소 하나를 씁니다. 웹사이트의 메일 도메인이 포함된 전체 주소 또는 `support`처럼 로컬 이름을 사용합니다. 비밀번호를 비워 두면 자동으로 생성됩니다. 페이지를 떠나기 전에 결과 화면에서 생성된 비밀번호를 복사해 두십시오.
- **백업:** 매일 밤 자동 백업 (7개 보관), 인터페이스에서 복원, rclone을 통한 외부 복사 (Google Drive, S3(Cloudflare R2, AWS, Wasabi), Backblaze B2, SFTP, WebDAV 또는 FTP). 각 MANIFEST는 서버 고유의 키로 서명됩니다.
- **보안:** SSH나 패널 포트를 잠그지 않는 nftables 방화벽, OWASP CRS가 포함된 ModSecurity, fail2ban, 2단계 인증(TOTP), Cloudflare 뒤에서 방문자의 실제 IP 주소 확인.
- **모니터링:** CPU, 메모리, 부하, 네트워크, 디스크, 서비스 상태를 24시간 동안 보여 줍니다.
- **업데이트:** 메인 메뉴의 **Update** 또는 `mpn update -apply`에서 실행합니다. 릴리스는 프로그램에 내장된 키와 서명이 일치할 때만 설치됩니다.
- **인터페이스**는 14개 언어(영어, 베트남어, 중국어 간체, 일본어, 한국어, 독일어, 프랑스어, 스페인어, 브라질 포르투갈어, 인도네시아어, 러시아어, 터키어, 태국어, 필리핀어)를 지원하며, 밝은 테마와 어두운 테마를 모두 제공합니다.

## 작동 방식

- `mpn web`은 root 권한이 없는 사용자로 인터페이스를 제공합니다. Unix 소켓 `/run/mpn-web/web.sock`에서 대기하며, 이 소켓은 systemd가 유지하고 nginx와 phpMyAdmin만 열 수 있습니다. 앞단에는 TLS를 처리하는 nginx가 있습니다.
- Node.js와 Python 앱은 nginx만 접근할 수 있는 자체 Unix 소켓(`/run/mpn-app/<site>/app.sock`, 경로는 `SOCKET`과 `PORT`에 지정)에서 대기합니다. RHEL 계열에서는 `127.0.0.1`의 포트에서 대기합니다.
- `mpn root`는 root로 실행되는 보조 프로세스입니다. Unix 소켓에서 대기하며 고정된 작업 목록만 허용합니다. 모든 값은 명령줄 인수가 되기 전에 다시 검사하며, 셸은 사용하지 않습니다.
- 비밀번호, 개인 키, 인증서는 인수, 로그, 데이터베이스가 아니라 표준 입력으로 전달됩니다.
- 서버에 대한 모든 변경은 단계별 계획으로 처리됩니다. 기본적으로는 계획만 보여 주며, `-apply`를 붙여야 실행됩니다. `nginx -t`나 어떤 단계가 실패하면 이전 파일을 복원합니다.
- nginx는 모든 운영체제에서 1.30.9로 고정됩니다 (nginx.org에서 받고, `apt-mark hold` 또는 `dnf versionlock`으로 고정합니다). 따라서 `apt upgrade`나 `dnf upgrade`를 실행해도 해당 버전용으로 빌드된 모듈이 깨지지 않습니다 ([mpn-packages](https://github.com/marixdev/mpn-packages)). 모든 다운로드는 소스에 기록된 SHA-256과 비교하며, Node.js 릴리스에는 Node.js 릴리스 서명자의 유효한 서명도 있어야 합니다.
- 패널 데이터는 SQLite의 `/var/lib/mpn/mpn.db`(모드 0600)에 저장됩니다.

## 연관 저장소

패널은 다음 구성 요소를 릴리스에서 내려받고, 소스에 고정된 SHA-256으로 검사합니다.

| 저장소 | 패널이 사용하는 용도 | 고정 위치 |
|---|---|---|
| [marixdev/mpn-mail](https://github.com/marixdev/mpn-mail) | `/webmail/`의 웹메일 (수정된 lilmail) | `internal/mail/webmail.go` |
| [marixdev/mpn-packages](https://github.com/marixdev/mpn-packages) | nginx 1.30.9용으로 빌드된 PageSpeed 및 ModSecurity 모듈. AlmaLinux, Rocky Linux, CentOS Stream용 PHP 5.6 및 7.0~7.3, 그리고 OWASP CRS | `internal/installer/nginx.go`, `internal/installer/el.go` |

## 명령줄

```
mpn version | update | tune | plan | site | db | backup | cron | firewall | security | panel | cloud | app | wp | mail | services | root | web
```

하위 명령 뒤에 `-h`를 붙이면 해당 플래그를 볼 수 있습니다. 서버를 변경하는 명령은 `-apply`를 지정하지 않으면 실행 내용만 보여 줍니다. 비밀번호를 잊었다면 `mpn web passwd`를, 인증 앱을 잃어버렸다면 `mpn web 2fa-off`를 실행하십시오.

| 항목 | 위치 |
|---|---|
| 바이너리 | `/usr/local/bin/mpn`, 그리고 `/usr/local/bin/mpn-cloud` (외부 복사용 rclone이 포함된 같은 프로그램) |
| 패널 데이터베이스 | `/var/lib/mpn/mpn.db` |
| 사이트별 인증서 | `/etc/mpn/certs/<site>/` |
| 사이트별 nginx 로그 | `/var/log/mpn/sites/<site>/` |
| 백업 | `/var/backups/mpn/<site>/<time>/` |
| 백업 서명 키 | `/etc/mpn/backup.key` |
| 서비스 | `mpn-root`, `mpn-web.socket`, `mpn-web`, `mpn-renew.timer`, `mpn-backup.timer` |

## 소스에서 빌드하기

Go 1.27 이상이 필요합니다.

```sh
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -o mpn ./cmd/mpn
```

테스트는 `go test ./...`로 실행합니다. CI는 push할 때마다 gofmt, vet, 테스트, govulncheck를 실행합니다 ([ci.yml](../.github/workflows/ci.yml)). `v*` 태그를 push하면 GitHub Actions가 릴리스를 빌드하고 서명합니다 ([release.yml](../.github/workflows/release.yml)). 릴리스 노트는 [CHANGELOG.md](../CHANGELOG.md)에서 해당 버전 섹션을 가져옵니다. `internal/web`의 템플릿을 수정한 후에는 Tailwind v4로 CSS를 다시 빌드합니다: `tailwindcss -i assets/input.css -o assets/app.css --minify`. CodeMirror 편집기는 `tools/editor`에서 빌드합니다.

## 라이선스

Mini Panel은 [GNU General Public License v3.0](../LICENSE)에 따라 배포됩니다. 서드파티 라이브러리와 해당 라이선스는 [NOTICE](../NOTICE)에 나열되어 있습니다.
