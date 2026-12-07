package web

// English text of the "add a website" flow.
func init() {
	for k, v := range map[string]string{
		"page.sitenew":     "ウェブサイトを追加",
		"sites.new":        "ウェブサイトを追加",
		"new.title":        "ウェブサイトを追加",
		"new.sub":          "作成するウェブサイトの種類を選択してください。",
		"new.back":         "戻る",
		"new.create":       "ウェブサイトを作成",
		"new.desc.php":     "WordPressやLaravelなどのPHPウェブサイト。各ウェブサイトに専用のPHPプロセスプールが割り当てられます。",
		"new.desc.python":  "Python アプリケーション（Flask、Django、FastAPIなど）を、専用の仮想環境でサービスとして実行し、nginxがリクエストを転送します。",
		"new.desc.node":    "専用サービスとして実行されるNode.jsアプリケーション。nginxがリクエストを転送します。",
		"new.desc.static":  "既存のHTML、CSS、画像ファイルを配信します。",
		"new.desc.proxy":   "すべてのリクエストを、別のサーバー上のアプリケーションなど、別のアドレスに転送します。",
		"f.hosts.hint":     "ドメインを1つ入力してください（例: example.com）。wwwは概要で後から設定し、証明書はSSLタブで発行してください。",
		"f.user":           "ウェブサイトアカウント",
		"f.user.hint":      "このウェブサイトのメインのSSH/SFTPアカウントです。ドメインから自動入力されますが、変更できます。",
		"f.password":       "アカウントのパスワード",
		"f.password.hint":  "SSH/SFTPで使用します。作成後は結果ページに一度だけ表示されるので、必ず保存してください。",
		"f.password.gen":   "新しいパスワードを生成",
		"f.password.empty": "空欄にすると自動生成されます",
		"res.access":       "SSH/SFTPログイン\n  サーバー:     %s\n  ユーザー名:   %s\n  パスワード:   %s",
		"err.password":     "パスワードが無効です。空白、引用符、バックスラッシュ、バッククォートを含まない12～64文字で入力してください。",
		"err.sitename":     "ドメインからウェブサイト名を生成できませんでした。ドメインを確認してください。",
		"err.kind":         "ウェブサイトの種類が無効です。",
		"err.nohosts":      "ドメインを少なくとも1つ入力してください。",
		"err.userreserved": "アカウント名 %q はシステムで予約されています。別の名前を選択してください。",
		"err.userexists":   "アカウント %q はこのサーバーに既に存在します。別の名前を選択してください。",
		"err.userused":     "アカウント %q は既にウェブサイト %q で使用されています。別の名前を選択してください。",
		"err.siteused":     "%q という名前のウェブサイトは既に存在します。",
		"err.phpmissing":   "PHP %q がインストールされていません。次のコマンドでインストールしてください: mpn plan -php <version> -apply",
		"err.nodemissing":  "Node.js %q がインストールされていません。次のコマンドでインストールしてください: mpn plan -node <version> -apply",
		"new.nophp":        "PHPのバージョンがインストールされていません。次のコマンドでインストールしてください: mpn plan -php 8.4 -apply",
		"new.nonode":       "Node.jsのバージョンがインストールされていません。次のコマンドでインストールしてください: mpn plan -node 22 -apply",
		"err.exitstatus":   "コマンドが失敗しました。下の結果の詳細を確認してください。",
	} {
		ja[k] = v
	}
}
