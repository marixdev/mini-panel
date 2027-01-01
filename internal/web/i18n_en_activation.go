package web

func init() {
	for k, v := range map[string]string{
		"page.activation":         "Activate Mini Panel",
		"activation.description":  "Link this VPS to your Mini Panel Community account.",
		"activation.active":       "Activated",
		"activation.servers":      "My servers",
		"activation.instructions": "Copy the code and confirm it in your Community account, then check activation.",
		"activation.link":         "Open Community activation",
		"activation.poll":         "Check activation",
		"activation.privacy":      "Only the operating system and a protected server IP identifier are used. No local passwords or website data are sent.",
		"activation.begin":        "Start free activation",
		"activation.unavailable":  "Activation is temporarily unavailable. Please try again.",
		"activation.expired":      "This activation code has expired. Start again.",
	} {
		en[k] = v
	}
}
