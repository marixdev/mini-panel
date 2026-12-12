package web

func init() {
	for k, v := range map[string]string{
		"kind.go":      "Go / Linux 二进制程序",
		"new.desc.go":  "将编译好的 Go 或其他 Linux HTTP 应用作为网站服务运行。",
		"new.go.entry": "网站根目录内的可执行文件路径。应用通过 PORT 环境变量在 127.0.0.1 上监听。",
		"go.run.hint":  "通过文件管理器上传 Linux 可执行文件，为网站帐户授予执行权限，然后应用网站配置以启动服务。",
		"page.benix":   "Benix",
		"benix.intro":  "从 GitHub 安装 Benix %s，网站和 API 共用一个域名。",
		"benix.deploy": "部署 Benix",
		"benix.apply":  "应用并重启",
		"benix.empty":  "尚未配置 Benix 网站。",
		"benix.dns":    "将域名指向此服务器，然后在网站的 SSL 选项卡签发证书。",
	} {
		zh[k] = v
	}
}
