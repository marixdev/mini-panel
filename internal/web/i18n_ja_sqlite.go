package web

func init() {
	for k, v := range map[string]string{
		"sqlite.note":         "SQLite データベースは公開ドキュメントルートの外に保存され、新しい署名付きバックアップに含まれます。ブラウザーでの編集はまだ利用できません。",
		"sqlite.restore.new":  "新しいデータベース ID",
		"sqlite.confirm.site": "ウェブサイト名を確認",
	} {
		ja[k] = v
	}
}
