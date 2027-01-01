package web

func init() {
	for k, v := range map[string]string{
		"ioncube.unavailable":  "ionCube 利用不可",
		"ioncube.selection":    "ionCube なしでも PHP は利用できます。アプリが必要とする場合は対応バージョンを選択してください。",
		"ioncube.current":      "PHP %s の ionCube Loader は利用できません。",
		"ioncube.php80":        "PHP 8.0 対応ローダーは同梱されていません。",
		"ioncube.alpinearm":    "Alpine ARM64 (musl) 対応ローダーは同梱されていません。",
		"ioncube.alpinelegacy": "Alpine の PHP 5.6 または 7.0 対応ローダーは同梱されていません。",
		"ioncube.elarm":        "旧 ARM64 ローダーは EL9/10 の SELinux enforcing と互換性がありません。",
		"ioncube.noloader":     "対応ローダーがないか、実行時チェックに失敗しました。",
	} {
		ja[k] = v
	}
}
