package web

// English text of the sign-in, first-run and not-found pages.
func init() {
	for k, v := range map[string]string{
		"notfound.description":     "このアドレスは存在しないか、変更されています。URL を確認するか、ホームページに戻ってください。",
		"setup.description":        "Mini Panel へのログインに使用する唯一のアカウントです。ユーザー名とパスワードを設定してください。",
		"setup.password.hint":      "12 文字以上で入力してください。パスフレーズも使用できます。",
		"login.code.hint":          "認証アプリに表示される 6 桁のコードを入力してください。",
		"login.description":        "管理者アカウントでログインしてください。",
		"notfound.document.title":  "ページが見つかりません - Mini Panel",
		"setup.username.hint":      "英小文字、数字、ハイフンのみ",
		"setup.submit":             "アカウントを作成してログイン",
		"notfound.heading":         "ページが見つかりません",
		"login.document.title":     "ログイン - Mini Panel",
		"setup.heading":            "アカウントを作成",
		"foot.cpu":                 "%s CPU",
		"foot.ram":                 "%s RAM",
		"login.heading":            "パネルにログイン",
		"setup.document.title":     "Mini Panel のセットアップ",
		"notfound.back":            "戻る",
		"setup.badge":              "初期設定",
		"login.code.heading":       "確認コードを入力",
		"setup.password.confirm":   "パスワードの確認",
		"setup.locked":             "インストール完了時に表示されたセットアップリンクからこのページを開いてください。リンクが見つからない場合は、SSH でサーバーに接続し、次のコマンドを実行してください。",
		"setup.locked.hint":        "このリンクは最初のアカウントが作成されるまで有効です。",
		"notfound.home":            "ホームページへ",
		"auth.username":            "ユーザー名",
		"auth.password.show.label": "パスワードを表示",
		"auth.skip":                "フォームへ移動",
		"auth.code":                "確認コード",
		"auth.signin":              "ログイン",
		"auth.confirm":             "確認",
		"auth.password":            "パスワード",
		"auth.password.show":       "表示",
		"auth.password.hide":       "非表示",
		"language.label":           "言語",
	} {
		ja[k] = v
	}
}
