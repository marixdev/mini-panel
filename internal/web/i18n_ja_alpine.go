package web

func init() {
	for k, v := range map[string]string{
		"alpine.site.local":          "ウェブサイトの HTTP はこのサーバー（ループバック）からのみアクセスできます。",
		"alpine.ssh.local":           "SSH/SFTP はこのサーバーからのみ利用できます。リモートでファイルにアクセスするにはパネルのファイルマネージャーまたはターミナルを使用してください。",
		"alpine.backup.note":         "RAM が 512 MiB 以上の構成では毎日のローカルバックアップが利用できます。それ未満は手動バックアップです。復元は保存済みファイルとテーブルを上書きしますが、無関係な新しいファイルは保持します。",
		"alpine.ssl.local":           "カスタム証明書のみ使用できます。HTTPS はこのサーバーからのみアクセスでき、自動発行と更新は利用できません。",
		"alpine.website.unsupported": "選択したサイトの種類、PHP バージョン、またはアプリは非対応です。Alpine の WordPress にはネイティブ PHP 8.3–8.5 が必要です。",
		"alpine.webmail.local":       "Webmail はループバックでのみ待ち受けます。SSH トンネルを使用するか、無効化してから公開アクセスを明示的に有効にしてください。",
		"alpine.webmail.public":      "Webmail へのリモートアクセスを許可する（HTTPS ポートをサーバーとプロバイダーのファイアウォールで許可する必要があります）",
		"alpine.runtime.title":       "アプリケーション実行環境",
	} {
		ja[k] = v
	}
}
