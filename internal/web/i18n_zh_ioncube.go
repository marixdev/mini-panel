package web

func init() {
	for k, v := range map[string]string{
		"ioncube.unavailable":  "ionCube 不可用",
		"ioncube.selection":    "PHP 仍可在没有 ionCube 的情况下使用。若应用需要它，请选择兼容版本。",
		"ioncube.current":      "PHP %s 的 ionCube Loader 不可用。",
		"ioncube.php80":        "未捆绑兼容 PHP 8.0 的加载器。",
		"ioncube.alpinearm":    "未捆绑兼容 Alpine ARM64 (musl) 的加载器。",
		"ioncube.alpinelegacy": "未捆绑兼容 Alpine PHP 5.6 或 7.0 的加载器。",
		"ioncube.elarm":        "旧版 ARM64 加载器与 EL9/10 的 SELinux 强制模式不兼容。",
		"ioncube.noloader":     "兼容加载器缺失或未通过运行时检查。",
	} {
		zh[k] = v
	}
}
