package web

// English text of the terminal.
func init() {
	for k, v := range map[string]string{
		"tab.terminal":    "ターミナル",
		"term.hint":       "ウェブサイトのアカウントでサインインしています。ここで入力した内容や表示された内容はパネルに保存されません。",
		"term.connecting": "接続中…",
		"term.connected":  "接続済み",
		"term.closed":     "セッションが終了しました",
		"term.failed":     "接続に失敗しました",
		"term.off":        "先に、このウェブサイトのSSH/SFTPアクセスを次のタブで有効にしてください:",
		"term.loginfail":  "ウェブサイトのアカウントでサインインできません。SSH/SFTPタブでパネルキーを確認してください。",
		"term.toomany":    "開いているターミナルが多すぎます。いくつか閉じてからもう一度お試しください。",
	} {
		ja[k] = v
	}
}
