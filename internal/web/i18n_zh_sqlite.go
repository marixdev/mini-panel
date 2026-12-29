package web

func init() {
	for k, v := range map[string]string{
		"page.sqlitebrowse":     "SQLite",
		"sqlite.browser.open":   "浏览",
		"sqlite.browser.note":   "只读预览：最多 50 张表、20 列和 20 行。长值会被截断。",
		"sqlite.browser.tables": "数据表",
		"sqlite.browser.error":  "无法打开 SQLite 预览。",
		"sqlite.note":           "SQLite 数据库保存在公开网站根目录之外，并包含在新的签名备份中。暂不支持通过浏览器编辑。",
		"sqlite.restore.new":    "新数据库 ID",
		"sqlite.confirm.site":   "确认网站名称",
	} {
		zh[k] = v
	}
}
