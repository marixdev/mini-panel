package web

// English text of the shell of every page: the name, the navigation, the sign-in form and the errors of the first-run page.
func init() {
	for k, v := range map[string]string{
		"app.name":         "Mini Panel",
		"theme.toggle":     "ライト/ダークテーマを切り替え",
		"nav.main":         "メインナビゲーション",
		"nav.skip":         "コンテンツへ移動",
		"login.title":      "ログイン",
		"login.wrong":      "ユーザー名またはパスワードが正しくありません。",
		"login.locked":     "失敗回数が上限に達しました。%d 秒後に再試行してください。",
		"page.login":       "ログイン",
		"page.setup":       "Mini Panel のセットアップ",
		"page.notfound":    "ページが見つかりません",
		"setup.err.user":   "ユーザー名が無効です。小文字の英字、数字、ハイフン、アンダースコアを使用し、英字で始めてください。",
		"setup.err.short":  "パスワードは %d 文字以上にしてください。",
		"setup.err.long":   "パスワードが長すぎます(最大256文字)。",
		"setup.err.match":  "パスワードが一致しません。",
		"setup.err.hash":   "パスワードをハッシュ化できませんでした。もう一度お試しください。",
		"setup.err.nosave": "アカウントを保存できません。アカウントの保存先が設定されていません。",
		"setup.err.write":  "アカウントを保存できませんでした: %s",
	} {
		ja[k] = v
	}
}
