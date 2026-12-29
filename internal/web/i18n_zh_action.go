package web

func init() {
	for k, v := range map[string]string{
		"action.group.site_extensions": "更改 PHP 扩展",
		"page.action2fa":               "确认操作",
		"action.title":                 "操作保护",
		"action.scope":                 "保护范围",
		"action.login":                 "仅登录",
		"action.advanced":              "登录及选定操作",
		"action.choose":                "受保护的操作",
		"action.scopehint":             "选择需要新验证码的操作。现有权限仍然有效。",
		"action.fresh":                 "请使用新验证码，已用于登录或确认操作的验证码不能重复使用。",
		"action.save":                  "保存保护设置",
		"action.saved":                 "操作保护已保存",
		"action.invalid":               "请选择有效的保护范围及至少一项操作。",
		"action.expired":               "确认已过期或无效，请重新发起操作。",
		"action.locked":                "尝试次数或待确认操作过多，请稍后重试。",
		"action.wrong":                 "验证码无效或已使用，请等待下一个验证码。",
		"action.confirmhint":           "输入验证码前请核对操作。确认将在两分钟后过期。",
		"action.confirm":               "验证并继续",
		"action.group.site_create":     "创建网站",
		"action.group.site_delete":     "删除网站",
		"action.group.site_kind":       "更改网站类型",
		"action.group.db_delete":       "删除数据库",
		"action.group.db_password":     "更改数据库密码",
		"action.group.backup_restore":  "恢复备份",
		"action.group.vhost":           "编辑 Nginx 配置",
		"action.group.terminal":        "打开终端",
		"action.group.ssh":             "管理 SSH/SFTP 访问",
		"action.group.users":           "管理用户账户和权限",
		"action.group.password":        "更改账户密码",
		"action.group.security":        "更改安全设置",
		"action.group.services":        "管理服务",
		"action.group.update":          "更新 Mini Panel",
		"action.group.uninstall":       "卸载 Mini Panel",
	} {
		zh[k] = v
	}
}
