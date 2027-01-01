package web

func init() {
	for k, v := range map[string]string{
		"page.activation":         "激活 Mini Panel",
		"activation.description":  "将此 VPS 与 Mini Panel 社区账号关联。",
		"activation.active":       "已激活",
		"activation.servers":      "我的服务器",
		"activation.instructions": "复制验证码，在社区账号中确认，然后检查激活状态。",
		"activation.link":         "打开社区激活页面",
		"activation.poll":         "检查激活",
		"activation.privacy":      "仅使用操作系统和受保护的服务器 IP 标识，不发送本地密码或网站数据。",
		"activation.begin":        "开始免费激活",
		"activation.unavailable":  "暂时无法激活，请重试。",
		"activation.expired":      "激活码已过期，请重新开始。",
	} {
		zh[k] = v
	}
}
