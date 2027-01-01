package web

func init() {
	for k, v := range map[string]string{
		"page.sqlitebrowse":       "SQLite",
		"sqlite.browser.open":     "管理",
		"sqlite.browser.note":     "选择带链接的单元格进行编辑。预览最多 50 张表、20 列和 20 行；长值会被截短。",
		"sqlite.browser.tables":   "数据表",
		"sqlite.browser.error":    "无法打开 SQLite 预览。",
		"sqlite.note":             "SQLite 数据库为私有文件，并包含在新签名的备份中。",
		"sqlite.restore.new":      "新数据库 ID",
		"sqlite.confirm.site":     "确认网站名称",
		"sqlite.path":             "数据库路径",
		"sqlite.path.copy":        "复制路径",
		"sqlite.unavailable":      "请先在服务中安装 SQLite。",
		"sqlite.remove.warn":      "永久删除数据库。请先停止应用、关闭连接并备份。存在 journal 或 WAL 文件时拒绝删除。",
		"sqlite.edit":             "保存更改",
		"sqlite.value":            "值",
		"sqlite.edit.unsupported": "此单元格不可编辑（二进制数据、生成列或超过 4096 字节）。",
		"sqlite.edit.error":       "无法保存更改，请刷新后重试。",
	} {
		zh[k] = v
	}
}
