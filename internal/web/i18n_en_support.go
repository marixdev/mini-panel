package web

func init() {
	for k, v := range map[string]string{
		"page.support":        "Support Center",
		"support.activate":    "Activate Mini Panel to use support.",
		"support.unavailable": "Support is temporarily unavailable. Please try again.",
		"support.staff":       "Support team",
		"support.you":         "You",
		"support.reply":       "Reply",
		"support.privacy":     "Do not include passwords, private keys or sensitive website data.",
		"support.send":        "Send",
		"support.new":         "New ticket",
		"support.subject":     "Subject",
		"support.message":     "Describe the problem",
		"support.tickets":     "My tickets",
		"support.empty":       "No tickets yet.",
	} {
		en[k] = v
	}
}
