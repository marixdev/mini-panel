package web

// English text of the terminal.
func init() {
	for k, v := range map[string]string{
		"tab.terminal":              "ターミナル",
		"term.hint":                 "ウェブサイトのアカウントでサインインしています。",
		"term.connecting":           "接続中…",
		"term.connected":            "接続済み",
		"term.closed":               "セッションが終了しました",
		"term.failed":               "接続に失敗しました",
		"term.off":                  "先に、このウェブサイトのSSH/SFTPアクセスを次のタブで有効にしてください:",
		"term.loginfail":            "ウェブサイトのアカウントでサインインできません。SSH/SFTPタブでパネルキーを確認してください。",
		"term.toomany":              "開いているターミナルが多すぎます。いくつか閉じてからもう一度お試しください。",
		"term.snippets":             "保存済みコマンド",
		"term.snippets.add":         "保存するコマンドを追加",
		"term.snippets.insert":      "端末に挿入",
		"term.snippets.invalid":     "名前と制御文字を含まない1行のコマンドを入力してください。",
		"term.snippets.unavailable": "サーバーでコマンドを読み込みまたは保存できませんでした。",
		"site.insights.hint":        "Google Lighthouse でサイトを測定します。",
		"site.insights.open":        "パフォーマンスを測定",
		"site.insights.mobile":      "モバイル",
		"site.insights.desktop":     "デスクトップ",
		"site.insights.score":       "パフォーマンス スコア",

		"site.insights.error":       "Google からレポートが返されませんでした。",
		"site.insights.quota":       "PageSpeed の割り当てを超えました。専用 API キーを使うか Google で開いてください。",
		"site.insights.key.error":   "Google Cloud で API キーと権限を確認してください。",
		"site.insights.audit.error": "Lighthouse は測定を完了できませんでした。",
		"site.insights.google":      "Google の PageSpeed Insights を開く",
		"site.insights.key.set":     "保存済み",
		"site.dns.hint":             "管理するゾーンの Zone Read と DNS Edit 権限を持つ API トークンを接続します。",
		"site.dns.error":            "Cloudflare リクエストに失敗しました。トークンとレコードを確認してください。",
		"page.cloudflare-dns":       "Cloudflare DNS",
		"site.dns.legacy":           "既存のサイト接続を使用",
		"site.dns.open":             "ゾーンを開く",
		"site.dns.connect":          "Cloudflare に接続",
		"site.dns.disconnect":       "接続を解除",
		"site.dns.add":              "DNS レコードを追加",
		"site.dns.value":            "値",
		"site.dns.priority":         "優先度",
		"site.dns.confirm":          "削除を確認",
		"term.history.notice":       "管理者は Bash コマンドを最大72時間閲覧できます。",
		"term.history":              "コマンド履歴",
		"term.history.retention":    "過去72時間の Bash コマンド。時刻は UTC です。",
		"term.history.empty":        "記録されたコマンドはありません。",
		"term.history.error":        "履歴を読み込めませんでした。",
	} {
		ja[k] = v
	}
}
