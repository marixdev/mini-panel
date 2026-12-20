package web

func init() {
	for k, v := range map[string]string{
		"kind.change":      "更改网站类型",
		"kind.target":      "新网站类型",
		"kind.configure":   "配置",
		"kind.change.hint": "请先准备应用文件。从静态类型切换后，自动部署会暂停。",
		"kind.change.port": "留空以使用默认套接字或自动分配的端口。",

		"kind.go":      "Go / Linux 二进制程序",
		"new.desc.go":  "将编译好的 Go 或其他 Linux HTTP 应用作为网站服务运行。",
		"new.go.entry": "网站根目录内的可执行文件路径。应用通过 PORT 环境变量在 127.0.0.1 上监听。",
		"go.run.hint":  "通过文件管理器上传 Linux 可执行文件，为网站帐户授予执行权限，然后应用网站配置以启动服务。",
	} {
		zh[k] = v
	}
}
