package web

// English text of the vHost tab.
func init() {
	for k, v := range map[string]string{
		"tab.vhost":        "vHost",
		"vh.title":         "ウェブサイトのnginx設定",
		"vh.sub":           "このウェブサイトのnginxサーバーブロックを直接編集します。パネルは読み込む前に nginx -t を実行します。",
		"vh.custom.badge":  "カスタム設定",
		"vh.default.badge": "パネル生成",
		"vh.custom.warn":   "このウェブサイトはカスタム設定を使用しています。デフォルトに戻すまで、ドメイン、SSL、リダイレクトの変更は拒否されます。Let's Encryptの更新は引き続き動作します。",
		"vh.default.hint":  "パネルは、ウェブサイトのドメイン、SSL、設定からこの設定を生成します。編集を保存すると、ウェブサイトはカスタム版に切り替わります。",
		"vh.text":          "設定",
		"vh.hint":          "最大 %d KB。nginx -t が失敗した場合は、実行中の設定が維持されます。",
		"vh.hint.ssl":      "SSLが有効です。Let's Encryptが証明書を更新できるよう、location /.well-known/acme-challenge/ を残してください。",
		"vh.save":          "保存して適用",
		"vh.reset.title":   "デフォルト設定に戻す",
		"vh.reset.warn":    "カスタム設定は破棄され、現在の設定から再生成されます。先に編集内容を別の場所にコピーしてください。",
		"vh.reset.btn":     "デフォルトに戻す",
		"act.vhost.save":   "ウェブサイト %s のnginx設定を保存",
		"act.vhost.reset":  "ウェブサイト %s のnginx設定をリセット",
		"vh.fail":          "設定は保存されませんでした",
		"vh.err.check":     "無効な設定: %s。",
		"vh.err.nginx":     "適用できませんでした。実行中の設定は維持されています。下のnginxエラーを確認してください。",
		"vh.err.custom":    "ウェブサイトがカスタムnginx設定を使用している間は、この操作は利用できません。先にvHostタブでデフォルトに戻してください。",
	} {
		ja[k] = v
	}
}
