package web

func init() {
	for k, v := range map[string]string{
		"alpine.site.local":          "网站 HTTP 仅能从本服务器（回环地址）访问。",
		"alpine.ssh.local":           "SSH/SFTP 仅能从本服务器访问。远程访问文件请使用面板中的文件管理器或终端。",
		"alpine.backup.note":         "内存至少为 512 MiB 的配置支持每日本地备份；更低配置使用手动备份。恢复会覆盖已归档的文件和表，但保留无关的新文件。",
		"alpine.ssl.local":           "仅支持自定义证书。HTTPS 仅能从本服务器访问；不支持自动签发和续期。",
		"alpine.website.unsupported": "所选网站类型、PHP 版本或应用不受支持。Alpine 上的 WordPress 需要原生 PHP 8.3–8.5。",
		"alpine.webmail.local":       "Webmail 仅监听本地回环接口。请使用 SSH 隧道，或关闭后重新启用并明确允许公网访问。",
		"alpine.webmail.public":      "允许远程访问 Webmail（HTTPS 端口需在服务器和服务商防火墙中放行）",
		"alpine.runtime.title":       "应用运行环境",
	} {
		zh[k] = v
	}
}
