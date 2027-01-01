package web

func init() {
	for k, v := range map[string]string{
		"page.support":        "支持中心",
		"support.activate":    "激活 Mini Panel 以使用支持服务。",
		"support.unavailable": "支持服务暂时不可用，请重试。",
		"support.staff":       "支持团队",
		"support.you":         "你",
		"support.reply":       "回复",
		"support.privacy":     "请勿包含密码、私钥或敏感网站数据。",
		"support.send":        "发送",
		"support.new":         "新工单",
		"support.subject":     "主题",
		"support.message":     "描述问题",
		"support.tickets":     "我的工单",
		"support.empty":       "暂无工单。",
	} {
		zh[k] = v
	}
}
