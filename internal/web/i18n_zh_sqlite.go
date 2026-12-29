package web

func init() {
	for k, v := range map[string]string{
		"sqlite.note":         "SQLite 数据库保存在公开网站根目录之外，并包含在新的签名备份中。暂不支持通过浏览器编辑。",
		"sqlite.restore.new":  "新数据库 ID",
		"sqlite.confirm.site": "确认网站名称",
	} {
		zh[k] = v
	}
}
