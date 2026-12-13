package web

func init() {
	for k, v := range map[string]string{
		"kind.go":           "Go / Linux 二进制程序",
		"new.desc.go":       "将编译好的 Go 或其他 Linux HTTP 应用作为网站服务运行。",
		"new.go.entry":      "网站根目录内的可执行文件路径。应用通过 PORT 环境变量在 127.0.0.1 上监听。",
		"go.run.hint":       "通过文件管理器上传 Linux 可执行文件，为网站帐户授予执行权限，然后应用网站配置以启动服务。",
		"page.benix":        "Benix",
		"benix.intro":       "从 GitHub 安装 Benix %s，网站和 API 共用一个域名。",
		"benix.deploy":      "部署 Benix",
		"benix.apply":       "应用并重启",
		"benix.empty":       "尚未配置 Benix 网站。",
		"benix.dns":         "将域名指向此服务器，然后在网站的 SSL 选项卡签发证书。",
		"benix.benchmark":   "VPS 性能测试",
		"benix.local":       "测量此 VPS 的 CPU、内存和磁盘性能。除非发布，结果仅在当前会话保留 30 分钟。",
		"benix.running":     "正在运行基准测试，页面会自动刷新。",
		"benix.disk":        "磁盘性能",
		"benix.average":     "平均值",
		"benix.round":       "第 %d 次",
		"benix.seq.write":   "顺序写入",
		"benix.seq.read":    "顺序读取",
		"benix.latency":     "延迟",
		"benix.block":       "块大小",
		"benix.read.iops":   "读取 IOPS",
		"benix.write.iops":  "写入 IOPS",
		"benix.read.bw":     "读取带宽",
		"benix.write.bw":    "写入带宽",
		"benix.network":     "网络速度",
		"benix.endpoint":    "测速服务器",
		"benix.download":    "下载",
		"benix.upload":      "上传",
		"benix.run":         "运行性能测试",
		"benix.metric":      "指标",
		"benix.value":       "结果",
		"benix.public":      "查看公开报告",
		"benix.publish":     "公开结果",
		"benix.needs.https": "部署 Benix 并启用 HTTPS 后即可公开结果。",
		"benix.expired":     "结果已过期、已被替换或正在发布。",
	} {
		zh[k] = v
	}
}
