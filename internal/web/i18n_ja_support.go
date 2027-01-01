package web

func init() {
	for k, v := range map[string]string{
		"page.support":        "サポートセンター",
		"support.activate":    "サポートを利用するには Mini Panel を有効化してください。",
		"support.unavailable": "現在サポートを利用できません。再試行してください。",
		"support.staff":       "サポートチーム",
		"support.you":         "あなた",
		"support.reply":       "返信",
		"support.privacy":     "パスワード、秘密鍵、機密性の高いサイトデータを含めないでください。",
		"support.send":        "送信",
		"support.new":         "新規チケット",
		"support.subject":     "件名",
		"support.message":     "問題を説明",
		"support.tickets":     "マイチケット",
		"support.empty":       "チケットはありません。",
	} {
		ja[k] = v
	}
}
