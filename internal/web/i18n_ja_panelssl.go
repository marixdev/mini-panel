package web

// English text of the certificate card of the security page: the certificate of the panel and of the database browser, which share one.
func init() {
	for k, v := range map[string]string{
		"psl.title":            "パネルのSSL証明書",
		"psl.sub":              "パネルとphpMyAdminは1つの証明書を共有します。ドメインでアクセスすると、両方のポートでブラウザーの警告が表示されなくなります。",
		"psl.mode.selfsigned":  "自己署名",
		"psl.mode.letsencrypt": "Let's Encrypt",
		"psl.mode.custom":      "カスタム証明書",
		"psl.selfsigned.d":     "パネルは自己署名証明書を使用しているため、ブラウザーに警告が表示されます。ドメインをこのサーバーに向け、下で証明書を発行してください。",
		"psl.domain":           "ドメイン",
		"psl.urls":             "アクセス先アドレス",
		"psl.panel":            "パネル",
		"psl.pma":              "phpMyAdmin",
		"psl.notcover":         "現在の証明書はこのドメインに対応していません。",
		"psl.auto":             "Let's Encrypt。ウェブサイトの更新タイマーを使用して、有効期限の30日前に自動更新されます。",
		"psl.manual":           "カスタム証明書は自動更新されません。有効期限が切れる前に置き換えてください。",
		"psl.le.title":         "Let's Encryptで発行",
		"psl.le.desc":          "無料です。パネルがDNSを確認し、検証用にポート80でnginxのサーバーブロックを開き、両方のポートに証明書をインストールします。",
		"psl.le.btn":           "証明書を発行",
		"psl.le.replace":       "再発行",
		"psl.le.hint":          "ドメインのAレコードを%sに向け、プロバイダーのファイアウォールを含め、ポート80をインターネットに開放してください。パネル専用のドメインを使用してください。",
		"psl.own.title":        "カスタム証明書を使用",
		"psl.own.desc":         "上記のドメインに対応する、購入済みまたは外部で発行された証明書を貼り付けてください。",
		"psl.own.btn":          "証明書をインストール",
		"psl.relogin":          "変更後は、新しいドメインでパネルを開き、再度サインインしてください。セッションは元のアドレスに紐づいています。",
		"psl.off.title":        "自己署名証明書に戻す",
		"psl.off.warn":         "このドメインでパネルは応答しなくなります。IPアドレス経由では、自己署名証明書でアクセスできます。",
		"psl.off.btn":          "自己署名証明書を使用",
		"psl.fail":             "操作を完了できませんでした",
		"psl.err.domain":       "ドットを含む小文字のドメインを入力してください(例: panel.example.com)。IPアドレスは使用できません。",
		"psl.err.nokey":        "証明書の秘密鍵を貼り付けてください。",
		"psl.err.site":         "このドメインはWebサイトで使用されています。パネル用に別の名前を使用してください(例: panel.example.com)。",
		"psl.err.dns":          "このドメインはこのサーバーを指していません。Aレコードを確認し、数分後に再試行してください。",
		"act.psl.le":           "パネル用のLet's Encrypt証明書を発行",
		"act.psl.custom":       "パネル用のカスタム証明書をインストール",
		"act.psl.off":          "パネルの自己署名証明書に戻す",
	} {
		ja[k] = v
	}
}
