package web

// English text of the service ports card on the firewall page.
func init() {
	for k, v := range map[string]string{
		"port.title":           "サービスポート",
		"port.sub":             "SSH、パネル、phpMyAdmin、Webメールを別のポートに移動します。ファイアウォールとfail2banも変更に追従します。",
		"port.col.svc":         "サービス",
		"port.col.now":         "現在のポート",
		"port.col.new":         "新しいポート",
		"port.svc.ssh":         "SSH",
		"port.svc.panel":       "パネル",
		"port.svc.pma":         "phpMyAdmin",
		"port.svc.webmail":     "Webメール",
		"port.none":            "未インストール",
		"port.pma.none":        "まずサービスページでphpMyAdminをインストールしてください。",
		"port.webmail.none":    "パネルのインストール後に利用できます。",
		"port.webmail.off":     "(Webメールをオンにすると使用されます)",
		"port.busy":            "まず上記の変更を完了してください。",
		"port.change":          "変更",
		"port.cancel":          "キャンセルして元のポートを維持",
		"port.open":            "ポート%dでパネルを開く",
		"port.wait.ssh":        "SSHは現在%sと%sの両方で待ち受けています。",
		"port.wait.ssh.d":      "ポート%sで新しいSSHセッションを開いてください。正常に動作したら、古いポートを閉じます。開いているセッションはそのまま維持されます。何も操作しない場合、10分後に古いポートのみに戻ります。",
		"port.finish.ssh":      "動作しました。%sを閉じる",
		"port.wait.panel":      "パネルは現在ポート%dと%dの両方で応答します。",
		"port.wait.panel.go":   "新しいポートでパネルを開き、そこで変更を完了してください。自己署名証明書の場合、ブラウザーは証明書について再度警告を表示します。何も操作しない場合、10分後に古いポートのみに戻ります。",
		"port.wait.panel.here": "新しいポートでこのページを開いたため、正常に動作しています。古いポートを閉じて完了してください。",
		"port.finish.panel":    "ポート%dを閉じる",
		"port.hint.two":        "SSHとパネルは2段階で変更されます。まず新しいポートが古いポートと並行して開き、新しいポートの動作を確認した後でのみ古いポートが閉じます。",
		"port.hint.provider":   "プロバイダーが独自のファイアウォール(セキュリティグループ)を提供している場合は、先にそちらで新しいポートを開いてください。パネルからは変更できません。",
		"port.hint.detect":     "SSHポートはsshdから検出されます。プロバイダーが22以外のポートを設定している場合も同様です。ターミナルとファイルマネージャーは常に検出されたポートを使用します。",
		"port.fail":            "ポートを変更できませんでした",
		"port.err.bad":         "無効なポート: %s。",
		"port.err.svc":         "不明なサービスです。",
		"port.err.waiting":     "別のポート変更がまだ完了していません。先に完了またはキャンセルしてください。",
		"act.port.set":         "%sのポートを%dに変更",
		"act.port.finish":      "%sのポート変更を完了",
		"act.port.cancel":      "%sのポート変更をキャンセル",
	} {
		ja[k] = v
	}
}
