package web

// Simplified Chinese text of the terminal.
func init() {
	for k, v := range map[string]string{
		"tab.terminal":              "终端",
		"term.hint":                 "以网站账户身份登录。",
		"term.connecting":           "正在连接…",
		"term.connected":            "已连接",
		"term.closed":               "会话已结束",
		"term.failed":               "连接失败",
		"term.off":                  "请先在该标签页中为此网站启用 SSH/SFTP 访问",
		"term.loginfail":            "无法以网站账户登录。请到 SSH/SFTP 标签页检查面板密钥。",
		"term.toomany":              "打开的终端过多，请关闭一些后重试。",
		"term.snippets":             "已保存的命令",
		"term.snippets.add":         "新建常用命令",
		"term.snippets.insert":      "插入终端",
		"term.snippets.invalid":     "请输入名称和一行不含控制字符的命令。",
		"term.snippets.unavailable": "无法在服务器中读取或保存命令。",
		"site.insights.hint":        "使用 Google Lighthouse 测量网站性能。",
		"site.insights.open":        "测试性能",
		"site.insights.mobile":      "移动设备",
		"site.insights.desktop":     "桌面设备",
		"site.insights.score":       "性能分数",

		"site.insights.error":       "Google 未返回报告。",
		"site.insights.quota":       "PageSpeed 配额已用尽。请使用专用 API 密钥或在 Google 中打开。",
		"site.insights.key.error":   "请检查 Google Cloud 中的 API 密钥和权限。",
		"site.insights.audit.error": "Lighthouse 未完成测量。",
		"site.insights.google":      "在 Google 中打开 PageSpeed Insights",
		"site.insights.key.set":     "已保存",
		"site.dns.hint":             "连接一个对所需区域拥有 Zone Read 和 DNS Edit 权限的 API 令牌。",
		"site.dns.error":            "Cloudflare 请求失败。请检查令牌和记录。",
		"page.cloudflare-dns":       "Cloudflare DNS",
		"site.dns.legacy":           "使用网站已有的连接",
		"site.dns.open":             "打开区域",
		"site.dns.connect":          "连接 Cloudflare",
		"site.dns.disconnect":       "断开连接",
		"site.dns.add":              "添加 DNS 记录",
		"site.dns.value":            "值",
		"site.dns.priority":         "优先级",
		"site.dns.confirm":          "确认删除",
		"term.history.notice":       "管理员最多可查看 72 小时内的 Bash 命令。",
		"term.history":              "命令历史",
		"term.history.retention":    "最近 72 小时的 Bash 命令。时间以 UTC 显示。",
		"term.history.empty":        "暂无命令记录。",
		"term.history.error":        "无法读取命令历史。",
	} {
		zh[k] = v
	}
}
