package web

// English text of the Logs tab of a website.
func init() {
	for k, v := range map[string]string{
		"tab.logs":        "ログ",
		"log.title":       "ウェブサイトのログ",
		"log.sub":         "最新のログ行を表示します(最新が下)。読み取り専用です。",
		"log.kinds":       "ログの種類",
		"log.kind.access": "アクセス",
		"log.kind.error":  "エラー",
		"log.kind.app":    "アプリケーション",
		"log.search":      "次を含む行のみ表示",
		"log.search.ph":   "例: 404、IPアドレス、パス",
		"log.lines":       "行数",
		"log.show":        "表示",
		"log.size":        "ファイル全体のサイズ",
		"log.matched":     "一致した行",
		"log.truncated":   "大きなファイル: 末尾のみ検索しています",
		"log.view":        "ログの内容",
		"log.missing":     "%s にログはまだありません。ウェブサイトが最初のリクエストを受け取ると作成されます。",
		"log.empty":       "ログは空です。",
		"log.nomatch":     "このログの末尾に一致する行はありません。",
		"log.hint":        "アクセスログはリクエストを、エラーログはnginxのエラーを記録します。NodeおよびPythonのアプリケーションログはウェブサイトのサービスから取得されます。ログは毎日ローテーションされ、14世代分が保持されます。",
		"log.err.query":   "検索テキストが正しくないため、フィルタは適用されませんでした。",
	} {
		ja[k] = v
	}
}
