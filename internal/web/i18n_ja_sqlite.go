package web

func init() {
	for k, v := range map[string]string{
		"page.sqlitebrowse":     "SQLite",
		"sqlite.browser.open":   "閲覧",
		"sqlite.browser.note":   "読み取り専用のプレビュー：最大50テーブル、20列、20行。長い値は短縮されます。",
		"sqlite.browser.tables": "テーブル",
		"sqlite.browser.error":  "SQLiteプレビューを開けませんでした。",
		"sqlite.note":           "SQLite データベースは公開ドキュメントルートの外に保存され、新しい署名付きバックアップに含まれます。ブラウザーでの編集はまだ利用できません。",
		"sqlite.restore.new":    "新しいデータベース ID",
		"sqlite.confirm.site":   "ウェブサイト名を確認",
	} {
		ja[k] = v
	}
}
