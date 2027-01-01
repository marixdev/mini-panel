package web

func init() {
	for k, v := range map[string]string{
		"page.sqlitebrowse":       "SQLite",
		"sqlite.browser.open":     "管理",
		"sqlite.browser.note":     "リンク付きセルを選択して編集します。プレビューは最大50テーブル、20列、20行で、長い値は省略されます。",
		"sqlite.browser.tables":   "テーブル",
		"sqlite.browser.error":    "SQLiteプレビューを開けませんでした。",
		"sqlite.note":             "SQLite データベースは非公開で、新しい署名付きバックアップに含まれます。",
		"sqlite.restore.new":      "新しいデータベース ID",
		"sqlite.confirm.site":     "ウェブサイト名を確認",
		"sqlite.path":             "データベースのパス",
		"sqlite.path.copy":        "パスをコピー",
		"sqlite.unavailable":      "先にサービスから SQLite をインストールしてください。",
		"sqlite.remove.warn":      "完全に削除します。先にアプリを停止し、接続を閉じてバックアップしてください。journal または WAL ファイルがある場合は削除できません。",
		"sqlite.edit":             "変更を保存",
		"sqlite.value":            "値",
		"sqlite.edit.unsupported": "このセルは編集できません（バイナリ、生成列、または4096バイト超）。",
		"sqlite.edit.error":       "保存できませんでした。再読み込みして再試行してください。",
	} {
		ja[k] = v
	}
}
