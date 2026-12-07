package web

// English text of the page that adds the DNS records of a mail domain to Cloudflare.
func init() {
	for k, v := range map[string]string{
		"page.emailcf":          "Cloudflare で DNS を追加",
		"act.mail.cf":           "メールドメイン %s の DNS レコードを Cloudflare に追加",
		"mail.cf.btn":           "Cloudflare で DNS を追加",
		"mail.cf.back":          "メールに戻る",
		"mail.cf.title":         "Cloudflare に DNS レコードを追加",
		"mail.cf.sub":           "ドメイン %s は Cloudflare のネームサーバーを使用しています。パネルが以下のレコードを追加できます。",
		"mail.cf.recs":          "追加するレコード",
		"mail.cf.hostnote":      "メールホスト名 %s に A レコードがなく、このサーバーにパブリック IP がある場合は、プロキシなしの A レコードも追加されます。既存のレコードは保持されます。",
		"mail.cf.token.title":   "このドメインの DNS 編集をパネルに許可する",
		"mail.cf.step1.a":       "Cloudflare の API トークン作成ページを開きます:",
		"mail.cf.step2":         "「トークンを作成」を選択し、「ゾーン DNS を編集」テンプレートを選びます。",
		"mail.cf.step3":         "「ゾーンリソース」でゾーン %s を選択します。必要な権限: Zone · DNS · Edit および Zone · Zone · Read。",
		"mail.cf.step4":         "トークンを作成し、下に貼り付けてください。使用後は Cloudflare で削除してください。",
		"mail.cf.token":         "API トークン",
		"mail.cf.token.hint":    "この操作にのみ使用され、サーバーには保存されません。",
		"mail.cf.add":           "レコードを追加",
		"mail.cf.zone":          "ゾーン: %s",
		"mail.cf.st.added":      "追加済み",
		"mail.cf.st.exists":     "すでに存在します",
		"mail.cf.st.conflict":   "既存のレコードと競合しています",
		"mail.cf.st.failed":     "失敗",
		"mail.cf.nohostip":      "公開IPが検出されなかったため、%s のAレコードは追加されませんでした。手動で追加してください。",
		"mail.cf.conflict":      "既存のレコードが競合しています。パネルはこれを上書きも削除もしません。Cloudflareで確認して手動で変更してください。",
		"mail.cf.err.token":     "APIトークンが無効です。英数字、アンダースコア、ハイフンを使用して20～128文字で入力してください。",
		"mail.cf.err.nodomain":  "このドメインはメールサーバーに追加されていません。",
		"mail.cf.err.badtoken":  "CloudflareがこのAPIトークンを拒否しました。トークンを確認してください。",
		"mail.cf.err.noperm":    "トークンの権限が不足しています。対象のゾーンに対して Zone · DNS · Edit と Zone · Zone · Read を付与してください。",
		"mail.cf.err.nozone":    "このトークンではこのドメインのゾーンにアクセスできません。作成時に正しいゾーンを選択してください。",
		"mail.cf.err.ratelimit": "Cloudflareのレート制限に達しました。1分後にもう一度お試しください。",
		"mail.cf.err.network":   "このサーバーからCloudflareに接続できません。",
		"mail.cf.err.off":       "先にメールサーバーを有効にしてください。",
	} {
		ja[k] = v
	}
}
