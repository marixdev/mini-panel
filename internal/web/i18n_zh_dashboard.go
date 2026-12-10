package web

func init() {
	for k, v := range map[string]string{
		"page.dashboard":        "概览",
		"ui.operations":         "运维",
		"ui.protection":         "防护",
		"ui.observability":      "监控",
		"ui.system":             "系统",
		"ui.keys":               "键盘快捷键",
		"ui.keys.single":        "启用单键快捷键",
		"ui.search":             "快速搜索",
		"ui.search.placeholder": "查找页面或网站…",
		"ui.search.empty":       "未找到匹配结果。",
		"ui.close":              "关闭",
		"ui.open.source":        "开源控制面板",
		"ui.recent":             "最近活动",
		"ui.server":             "服务器信息",
		"ui.os":                 "操作系统",
		"ui.view.all":           "查看全部",
	} {
		zh[k] = v
	}
}
