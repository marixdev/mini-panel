package web

func init() {
	for k, v := range map[string]string{
		"kind.change":      "サイトの種類を変更",
		"kind.target":      "新しいサイトの種類",
		"kind.configure":   "設定",
		"kind.change.hint": "先にアプリのファイルを用意してください。静的サイトから切り替えると自動デプロイは停止します。",
		"kind.change.port": "空欄の場合は既定のソケットか自動割り当てのポートを使用します。",

		"kind.go":      "Go / Linux バイナリ",
		"new.desc.go":  "Go などでコンパイルした Linux HTTP アプリをウェブサイトのサービスとして実行します。",
		"new.go.entry": "サイトルートからの実行ファイルの相対パスです。アプリは環境変数 PORT のポートで 127.0.0.1 を待ち受けます。",
		"go.run.hint":  "ファイルマネージャーで実行ファイルをアップロードし、サイトユーザーに実行権限を与え、サイト設定を適用して起動します。",
	} {
		ja[k] = v
	}
}
