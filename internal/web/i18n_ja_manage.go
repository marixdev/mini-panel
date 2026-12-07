package web

// English text of the site list button and the cards at the end of the Overview tab.
func init() {
	for k, v := range map[string]string{
		"sites.manage": "管理",
		"ov.del.title": "ウェブサイトを削除",
		"ov.del.d":     "このウェブサイトのファイル、データベース、システムアカウント、設定を完全に削除します。この操作は元に戻せません。",
		"ov.del.btn":   "ウェブサイトを削除",
		"ps.title":     "ウェブサイトの高速化",
		"ps.sub":       "サーバー上でHTML、CSS、JSを自動的に軽量化し、画像を最適化して、コードを変更せずにページを高速化します。",
		"ps.on":        "有効",
		"ps.off":       "無効",
		"ps.gzip":      "ブラウザに送信する前にHTML、CSS、JSを軽量化して圧縮する",
		"ps.cache":     "画像を最適化・変換（PNG→JPEG/WebP）してサイズを削減する",
		"ps.btn.on":    "高速化を有効にする",
		"ps.btn.off":   "高速化を無効にする",
		"ps.note":      "最適化されたファイルはキャッシュされます。最初のリクエストは遅くなる場合がありますが、以降は高速になります。",
		"ps.custom":    "このウェブサイトは vHost タブでカスタムのnginx設定を使用しています。そこにpagespeedディレクティブを追加するか、デフォルト設定に戻してください。",
		"act.speed":    "ウェブサイト %s の高速化設定を変更",
	} {
		ja[k] = v
	}
}
