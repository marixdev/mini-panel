<p align="center"><img src="../logo.svg" alt="Mini Panel" width="72"></p>

<h1 align="center">Mini Panel</h1>

<p align="center">
Go で書かれた、小規模な VPS 向けの軽量なホスティングコントロールパネルです。単一のバイナリで、1 vCPU / 256 MiB RAM の環境でも快適に動作します。<br>
<a href="https://mpanel.biz">mpanel.biz</a> · <a href="https://mpanel.biz/install/">インストール</a> · <a href="https://github.com/marixdev/mini-panel/releases">リリース</a> · <a href="https://demo.mpanel.biz">デモ</a> · <a href="https://t.me/minipanelbiz">Telegram</a>
</p>

<p align="center"><a href="../README.md">English</a> · <a href="README.vi.md">Tiếng Việt</a> · <a href="README.zh.md">简体中文</a> · <b>日本語</b> · <a href="README.ko.md">한국어</a> · <a href="README.de.md">Deutsch</a> · <a href="README.fr.md">Français</a> · <a href="README.es.md">Español</a> · <a href="README.pt.md">Português (Brasil)</a> · <a href="README.id.md">Bahasa Indonesia</a> · <a href="README.ru.md">Русский</a> · <a href="README.tr.md">Türkçe</a> · <a href="README.th.md">ไทย</a> · <a href="README.fil.md">Filipino</a></p>

---

## インストール

root 権限で VPS にログインし、次のコマンドを実行します。

```sh
curl -fsSL https://mpanel.biz/install.sh | sh
```

インストーラーは SHA256SUMS の minisign 署名とチェックサムを検証します。PHP、Node.js、DB は任意です。

全 OS 系統で Nginx 1.30.9。PageSpeed は Debian/Ubuntu、EL、および完全メモリプロファイル（公称 512 MiB 以上）の Alpine amd64/arm64、ModSecurity は任意。SELinux enforcing を維持。

完了すると、表示されるセットアップリンク (`https://<IP>:2610/setup?t=…`) を開いて、管理者アカウントを作成します。リンクには一度だけ使えるキーが含まれており、アカウントが作成されるまで有効です。`mpn web setup-link` を実行すると、再度表示されます。

オプション: `MPN_VERSION=1.0.2` を指定するとバージョンを固定してインストールします。`MPN_PANEL_PORT=2610` を指定するとパネルのポートを変更します。

**対応 OS:** Ubuntu 22.04、24.04、26.04、Debian 12、13、AlmaLinux、Rocky Linux、CentOS Stream 9、10 (x86_64 または arm64 (aarch64))。RHEL 系では SELinux を有効のままにし、firewalld は無効にします (ファイアウォールはパネルが nftables で管理します)。


## 1.5.0 の対応範囲と制限

- RAM 最小 256 MiB、512 MiB 推奨。256 MiB では静的サイト、リバースプロキシ、PHP、SQLite CLI を利用でき、DB 管理や重いサービス、バックグラウンドアプリは非表示。128 MiB は正式サポート外。
- Alpine Linux 3.25（amd64/arm64）は OpenRC と musl ネイティブパッケージを使用。パネル HTTPS は 2610 固定、Web 公開（80/443）は既定で有効、SSH/SFTP は別設定。Alpine では MySQL は非対応。完全プロファイルで MariaDB、PostgreSQL、Valkey（Redis プロトコル）を利用可能。
- systemd の RAM 検出を修正し、個別プロセスの制限で機能が誤って非表示になる問題を解消。
- 全 OS 系統で Nginx 1.30.9。PageSpeed は Debian/Ubuntu、EL、および完全メモリプロファイル（公称 512 MiB 以上）の Alpine amd64/arm64、ModSecurity は任意。SELinux enforcing を維持。
- PHP 5.6、7.0–7.4、8.0–8.5、Node.js 18/20/22/24/26。旧版は互換性用。サイト概要 → PHP 拡張でサイト別に切替。互換性がある ionCube は準備され、有効化するまで無効。組み込み・未対応モジュールは切替不可。
- SQLite は任意でデーモン不要。サービスから導入し、完全プロファイルではサイト → データベースで Web ルート外の専用ファイルを作成・削除・管理。行・表の編集、JSON/CSV/リテラル INSERT SQL の入出力（1 回 100 行 / 64 KiB、ページ単位出力）。任意 SQL や完全ダンプ復元は不可。完全復元は署名付きバックアップを使用。
- アカウント設定でログインのみの TOTP または選択した重要操作の保護を設定・変更可能。サイト再作成時に委任権限は引き継がれない。生の nginx 設定は全体管理者のみ。DB ブラウザのチケットは範囲・期限付き。
- バックアップは WAL に対応した一貫性のある SQLite スナップショットを含み、既存 ID を上書きせず復元。Alpine の DNS Agent は独立した OpenRC サービス。権威 DNS は TCP/UDP 53 が必要。

- Alpine 3.25：curl がなければ `apk add curl` を実行します。サイトは既定で IPv4 と IPv6（80/443）に公開されます。プロバイダーのファイアウォールでこれらのポートを許可してください。パネルは 2610 固定です。更新前にバックアップしてください。バイナリの巻き戻しはデータ全体の復元ではありません。Alpine では更新ページまたは `mpn uninstall` から Mini Panel をアンインストールでき、事前にサイトをバックアップするオプションがあります。メールと DNS は別途エクスポートしてください。
- systemd バックグラウンドサービス、nginx の生 vHost 設定、systemd ログ手順は Debian/Ubuntu と EL 向けで、Alpine には適用されません。Alpine では利用可能なサイトログを使います。生 vHost の編集は全体管理者専用です。
- Alpine のフルメモリプロファイル（公称 512 MiB 以上）は、Nginx または Apache ハイブリッド、ネイティブまたはソースビルド PHP で WordPress マネージャーとワンクリック PHP アプリをサポートします（最低要件：WordPress ≥7.4; Laravel/Yii ≥8.2; CodeIgniter/CakePHP ≥8.2; phpBB ≥7.2）。PHP 8.1/8.2 は必要に応じて検証済み intl モジュールを使用します。Composer には 1 GiB を推奨します。旧 PHP は互換性専用で、依存関係の安全性チェックは回避しません。SSH/SFTP はサイトごとに有効化します。

[ionCube](https://github.com/marixdev/mini-panel/blob/main/docs/ioncube-compatibility.md)


## 機能

- **ウェブサイト:** PHP 5.6 および 7.0 から 8.5 (サイトごとに 1 つの PHP-FPM プール)、Node.js 18 から 24、Python、静的サイト、リバースプロキシ。各サイトには専用のシステムアカウント、ドメイン、SSH/SFTP、ファイルマネージャー、ウェブターミナル、cron、ログ、編集可能な vHost があります (読み込み前に `nginx -t` で検査されます)。
- **アプリインストーラー:** WordPress、Laravel、CodeIgniter 4、CakePHP、Yii 2、および WordPress マネージャー (更新、プラグイン、テーマ)。
- **SSL:** DNS チェックを先に行う Let's Encrypt と自動更新、カスタム証明書、CSR の生成。パネル自体の証明書も備えています。
- **データベース:** MariaDB または MySQL、データベースごとに 1 ユーザー、一時的なアカウントでサインインする phpMyAdmin。
- **メール** (初期状態では無効): Postfix、Dovecot、OpenDKIM。ドメイン、メールボックス、エイリアスは各ウェブサイト内で管理し、Cloudflare に直接追加できる MX/SPF/DKIM/DMARC レコードを用意しています。[mpn-mail](https://github.com/marixdev/mpn-mail) のウェブメールは、利用者がいないときに終了します。

  **ウェブサイト → メール** を開きます。新しいメールボックスのフォームには生成されたパスワードが入っており、変更もできます。一度に最大 50 件のメールボックスを作成するには、UTF-8 の CSV、Excel の `.xlsx` ブック、または UTF-8 の TXT ファイル (最大 256 KiB) をアップロードします。CSV と Excel の最初のワークシートは `address,password,quota_mb` の順に並べます。TXT は 1 行に 1 アドレスを書きます。ウェブサイトのメールドメインの完全なアドレス、または `support` のようなローカル名を使用します。パスワードを空欄にすると自動生成されます。ページを離れる前に、生成されたパスワードを結果画面からコピーしてください。
- **バックアップ:** 毎晩の自動バックアップ (7 世代保持)、インターフェースからの復元、rclone による外部へのコピー (Google Drive、S3 (Cloudflare R2、AWS、Wasabi)、Backblaze B2、SFTP、WebDAV、FTP)。各 MANIFEST は、マシン固有の鍵で署名されます。
- **セキュリティ:** SSH やパネルのポートをロックアウトしない nftables ファイアウォール、OWASP CRS 付きの ModSecurity、fail2ban、二要素認証 (TOTP)、Cloudflare の背後にいる訪問者の実 IP アドレス。
- **監視:** CPU、メモリ、負荷、ネットワーク、ディスク、サービス状態を 24 時間分表示します。
- **更新:** メインメニューの **Update** または `mpn update -apply` から実行します。リリースは、プログラムに組み込まれた鍵と署名が一致した場合にのみインストールされます。
- **インターフェース** は 14 言語 (英語、ベトナム語、簡体字中国語、日本語、韓国語、ドイツ語、フランス語、スペイン語、ブラジル・ポルトガル語、インドネシア語、ロシア語、トルコ語、タイ語、フィリピン語) に対応し、ライトテーマとダークテーマを選べます。

## 仕組み

- `mpn web` は、root 権限を持たないユーザーとしてインターフェースを提供します。Unix ソケット `/run/mpn-web/web.sock` で待ち受けます。このソケットは systemd が保持し、nginx と phpMyAdmin のみが開けます。前段には TLS を終端する nginx が置かれます。
- Node.js と Python のアプリは、nginx のみが接続できる専用の Unix ソケット (`/run/mpn-app/<site>/app.sock`、パスは `SOCKET` と `PORT` に設定) で待ち受けます。RHEL 系では、`127.0.0.1` のポートで待ち受けます。
- `mpn root` は root 権限で動作する補助プロセスです。Unix ソケットで待ち受け、固定された操作のリストのみを受け付けます。すべての値は、コマンドライン引数になる前に再検査されます。シェルは介在しません。
- パスワード、秘密鍵、証明書は、引数、ログ、データベースではなく標準入力を通して渡されます。
- マシンへのすべての変更は、手順の計画として扱われます。既定では内容を表示するだけで、`-apply` を付けたときに実行されます。`nginx -t` または手順のいずれかが失敗した場合は、古いファイルが復元されます。
- nginx はすべての OS で 1.30.9 に固定されます (nginx.org から取得し、`apt-mark hold` または `dnf versionlock` で保持します)。そのため、`apt upgrade` や `dnf upgrade` を実行しても、そのバージョン向けに作られたモジュールが壊れることはありません ([mpn-packages](https://github.com/marixdev/mpn-packages))。すべてのダウンロードは、ソースに記載された SHA-256 と照合されます。Node.js のリリースには、Node.js のリリース担当者による有効な署名も必要です。
- パネルのデータは SQLite の `/var/lib/mpn/mpn.db` (モード 0600) に保存されます。

## 関連リポジトリ

パネルは、これらのコンポーネントをリリースからダウンロードし、ソースに固定された SHA-256 を照合します。

| リポジトリ | パネルでの用途 | 固定先 |
|---|---|---|
| [marixdev/mpn-mail](https://github.com/marixdev/mpn-mail) | `/webmail/` のウェブメール (カスタマイズした lilmail) | `internal/mail/webmail.go` |
| [marixdev/mpn-packages](https://github.com/marixdev/mpn-packages) | nginx 1.30.9 向けにビルドした PageSpeed と ModSecurity モジュール。AlmaLinux、Rocky Linux、CentOS Stream 向けの PHP 5.6 と 7.0 から 7.3、および OWASP CRS | `internal/installer/nginx.go`、`internal/installer/el.go` |

## コマンドライン

```
mpn version | update | tune | plan | site | db | backup | cron | firewall | security | panel | cloud | app | wp | mail | services | root | web
```

サブコマンドの後に `-h` を付けると、そのフラグを確認できます。マシンを変更するコマンドは、`-apply` を指定しない限り、実行内容を表示するだけです。パスワードを忘れた場合は `mpn web passwd` を実行します。認証アプリを紛失した場合は `mpn web 2fa-off` を実行します。

| 内容 | 場所 |
|---|---|
| バイナリ | `/usr/local/bin/mpn`、および `/usr/local/bin/mpn-cloud` (rclone を含む同じプログラムで、外部へのコピーに使用) |
| パネルのデータベース | `/var/lib/mpn/mpn.db` |
| 各サイトの証明書 | `/etc/mpn/certs/<site>/` |
| 各サイトの nginx ログ | `/var/log/mpn/sites/<site>/` |
| バックアップ | `/var/backups/mpn/<site>/<time>/` |
| バックアップの署名鍵 | `/etc/mpn/backup.key` |
| サービス | `mpn-root`、`mpn-web.socket`、`mpn-web`、`mpn-renew.timer`、`mpn-backup.timer` |

## ソースからのビルド

Go 1.27 以降が必要です。

```sh
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -o mpn ./cmd/mpn
```

テストは `go test ./...` で実行します。CI は、push のたびに gofmt、vet、テスト、govulncheck を実行します ([ci.yml](../.github/workflows/ci.yml))。リリースは、`v*` タグを push すると GitHub Actions でビルドされ、署名されます ([release.yml](../.github/workflows/release.yml))。リリースノートは、その版の [CHANGELOG.md](../CHANGELOG.md) の該当セクションから作成されます。`internal/web` のテンプレートを編集したあとは、Tailwind v4 で CSS を再ビルドします: `tailwindcss -i assets/input.css -o assets/app.css --minify`。CodeMirror エディターは `tools/editor` でビルドされます。

## ライセンス

Mini Panel は [GNU General Public License v3.0](../LICENSE) の下で公開されています。サードパーティのライブラリとそのライセンスは [NOTICE](../NOTICE) に記載しています。
