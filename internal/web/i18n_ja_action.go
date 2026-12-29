package web

func init() {
	for k, v := range map[string]string{
		"action.group.site_extensions": "PHP 拡張機能の変更",
		"page.action2fa":               "操作の確認",
		"action.title":                 "操作の保護",
		"action.scope":                 "保護範囲",
		"action.login":                 "ログインのみ",
		"action.advanced":              "ログインと選択した操作",
		"action.choose":                "保護する操作",
		"action.scopehint":             "新しいコードが必要な操作を選択します。既存の権限は引き続き適用されます。",
		"action.fresh":                 "新しいコードを使用してください。使用済みコードは再利用できません。",
		"action.save":                  "保護設定を保存",
		"action.saved":                 "操作の保護を保存しました",
		"action.invalid":               "有効な保護範囲と少なくとも一つの操作を選択してください。",
		"action.expired":               "確認の期限切れまたは無効です。操作をやり直してください。",
		"action.locked":                "試行または保留中の操作が多すぎます。後で再試行してください。",
		"action.wrong":                 "コードが無効または使用済みです。次のコードをお待ちください。",
		"action.confirmhint":           "コードを入力する前に操作を確認してください。確認は2分で期限切れになります。",
		"action.confirm":               "確認して続行",
		"action.group.site_create":     "ウェブサイトの作成",
		"action.group.site_delete":     "ウェブサイトの削除",
		"action.group.site_kind":       "ウェブサイトの種類の変更",
		"action.group.db_delete":       "データベースの削除",
		"action.group.db_password":     "データベースのパスワード変更",
		"action.group.backup_restore":  "バックアップの復元",
		"action.group.vhost":           "Nginx 設定の編集",
		"action.group.terminal":        "ターミナルを開く",
		"action.group.ssh":             "SSH/SFTP アクセスの管理",
		"action.group.users":           "ユーザーと権限の管理",
		"action.group.password":        "アカウントのパスワード変更",
		"action.group.security":        "セキュリティ設定の変更",
		"action.group.services":        "サービスの管理",
		"action.group.update":          "Mini Panel の更新",
		"action.group.uninstall":       "Mini Panel のアンインストール",
	} {
		ja[k] = v
	}
}
