package web

// English text of the terminal.
func init() {
	for k, v := range map[string]string{
		"tab.terminal":    "Terminal",
		"term.hint":       "Web sitesi hesabıyla oturum açıldı. Panel, burada yazdıklarınızı veya gördüklerinizi saklamaz.",
		"term.connecting": "Bağlanılıyor…",
		"term.connected":  "Bağlandı",
		"term.closed":     "Oturum sona erdi",
		"term.failed":     "Bağlantı başarısız",
		"term.off":        "Önce şu sekmeden bu web sitesi için SSH/SFTP erişimini etkinleştirin:",
		"term.loginfail":  "Web sitesi hesabıyla oturum açılamıyor. SSH/SFTP sekmesindeki panel anahtarını kontrol edin.",
		"term.toomany":    "Çok fazla terminal açık. Bazılarını kapatıp tekrar deneyin.",
	} {
		tr[k] = v
	}
}
