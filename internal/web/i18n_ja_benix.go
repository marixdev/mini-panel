package web

func init() {
	for k, v := range map[string]string{
		"kind.go":           "Go / Linux バイナリ",
		"new.desc.go":       "Go などでコンパイルした Linux HTTP アプリをウェブサイトのサービスとして実行します。",
		"new.go.entry":      "サイトルートからの実行ファイルの相対パスです。アプリは環境変数 PORT のポートで 127.0.0.1 を待ち受けます。",
		"go.run.hint":       "ファイルマネージャーで実行ファイルをアップロードし、サイトユーザーに実行権限を与え、サイト設定を適用して起動します。",
		"page.benix":        "Benix",
		"benix.intro":       "GitHub から Benix %s をインストールします。ウェブサイトと API は同じドメインを使います。",
		"benix.deploy":      "Benix をデプロイ",
		"benix.apply":       "適用して再起動",
		"benix.empty":       "Benix サイトはまだ設定されていません。",
		"benix.dns":         "ドメインをこのサーバーに向け、サイトの SSL タブで証明書を発行してください。",
		"benix.benchmark":   "VPS ベンチマーク",
		"benix.local":       "この VPS の CPU、メモリ、ディスクを測定します。公開するまで、結果は現在のセッションに 30 分間保持されます。",
		"benix.running":     "ベンチマークを実行中です。ページは自動更新されます。",
		"benix.disk":        "ディスク性能",
		"benix.average":     "平均",
		"benix.round":       "第%d回",
		"benix.seq.write":   "シーケンシャル書き込み",
		"benix.seq.read":    "シーケンシャル読み込み",
		"benix.latency":     "レイテンシ",
		"benix.block":       "ブロックサイズ",
		"benix.read.iops":   "読み込み IOPS",
		"benix.write.iops":  "書き込み IOPS",
		"benix.read.bw":     "読み込み帯域",
		"benix.write.bw":    "書き込み帯域",
		"benix.network":     "ネットワーク速度",
		"benix.endpoint":    "測定サーバー",
		"benix.download":    "ダウンロード",
		"benix.upload":      "アップロード",
		"benix.run":         "ベンチマークを実行",
		"benix.metric":      "指標",
		"benix.value":       "結果",
		"benix.public":      "公開レポートを表示",
		"benix.publish":     "結果を公開",
		"benix.needs.https": "結果を公開するには Benix をデプロイして HTTPS を有効にしてください。",
		"benix.expired":     "結果は期限切れ、更新済み、または公開中です。",
	} {
		ja[k] = v
	}
}
