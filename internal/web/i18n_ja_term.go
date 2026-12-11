package web

// English text of the terminal.
func init() {
	for k, v := range map[string]string{
		"tab.terminal":              "ターミナル",
		"term.hint":                 "ウェブサイトのアカウントでサインインしています。ここで入力した内容や表示された内容はパネルに保存されません。",
		"term.connecting":           "接続中…",
		"term.connected":            "接続済み",
		"term.closed":               "セッションが終了しました",
		"term.failed":               "接続に失敗しました",
		"term.off":                  "先に、このウェブサイトのSSH/SFTPアクセスを次のタブで有効にしてください:",
		"term.loginfail":            "ウェブサイトのアカウントでサインインできません。SSH/SFTPタブでパネルキーを確認してください。",
		"term.toomany":              "開いているターミナルが多すぎます。いくつか閉じてからもう一度お試しください。",
		"term.snippets":             "保存済みコマンド",
		"term.snippets.hint":        "このサイトとパネルのアカウントごとにブラウザーへ保存されます。シェルのプロンプトに挿入し、確認してから Enter を押してください。",
		"term.snippets.insert":      "端末に挿入",
		"term.snippets.invalid":     "名前と制御文字を含まない1行のコマンドを入力してください。",
		"term.snippets.unavailable": "ブラウザーでコマンドを読み込みまたは保存できませんでした。",
	} {
		ja[k] = v
	}
}
