package web

func init() {
	for k, v := range map[string]string{
		"page.activation":         "Mini Panel の有効化",
		"activation.description":  "この VPS を Mini Panel Community アカウントにリンクします。",
		"activation.active":       "有効化済み",
		"activation.servers":      "マイサーバー",
		"activation.instructions": "コードをコピーし、Community アカウントで確認してから有効化を確認してください。",
		"activation.link":         "Community の有効化ページを開く",
		"activation.poll":         "有効化を確認",
		"activation.privacy":      "OS と保護されたサーバー IP 識別子のみを使用します。ローカルのパスワードやウェブサイトのデータは送信しません。",
		"activation.begin":        "無料の有効化を開始",
		"activation.unavailable":  "現在有効化できません。再試行してください。",
		"activation.expired":      "有効化コードの期限が切れました。やり直してください。",
	} {
		ja[k] = v
	}
}
