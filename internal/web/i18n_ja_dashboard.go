package web

func init() {
	for k, v := range map[string]string{
		"page.dashboard":        "概要",
		"ui.operations":         "運用",
		"ui.protection":         "保護",
		"ui.observability":      "監視",
		"ui.system":             "システム",
		"ui.keys":               "キーボードショートカット",
		"ui.keys.single":        "単一キーのショートカットを有効にする",
		"ui.search":             "クイック検索",
		"ui.search.placeholder": "ページやウェブサイトを検索…",
		"ui.search.empty":       "一致する結果はありません。",
		"ui.close":              "閉じる",
		"ui.open.source":        "オープンソースの管理パネル",
		"ui.recent":             "最近のアクティビティ",
		"ui.server":             "サーバー情報",
		"ui.os":                 "オペレーティングシステム",
		"ui.view.all":           "すべて表示",
	} {
		ja[k] = v
	}
}
