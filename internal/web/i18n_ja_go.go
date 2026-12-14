package web

func init() {
	for k, v := range map[string]string{
		"kind.go":      "Go / Linux バイナリ",
		"new.desc.go":  "Go などでコンパイルした Linux HTTP アプリをウェブサイトのサービスとして実行します。",
		"new.go.entry": "サイトルートからの実行ファイルの相対パスです。アプリは環境変数 PORT のポートで 127.0.0.1 を待ち受けます。",
		"go.run.hint":  "ファイルマネージャーで実行ファイルをアップロードし、サイトユーザーに実行権限を与え、サイト設定を適用して起動します。",
	} {
		ja[k] = v
	}
}
