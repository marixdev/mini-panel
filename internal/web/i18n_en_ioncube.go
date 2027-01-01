package web

func init() {
	for k, v := range map[string]string{
		"ioncube.unavailable":  "ionCube unavailable",
		"ioncube.selection":    "PHP can still be used without ionCube. Select a compatible version if your application requires it.",
		"ioncube.current":      "ionCube Loader is unavailable for PHP %s.",
		"ioncube.php80":        "No compatible PHP 8.0 loader is bundled.",
		"ioncube.alpinearm":    "No compatible Alpine ARM64 (musl) loader is bundled.",
		"ioncube.alpinelegacy": "No compatible Alpine loader for PHP 5.6 or 7.0 is bundled.",
		"ioncube.elarm":        "The legacy ARM64 loader is incompatible with enforcing SELinux on EL9/10.",
		"ioncube.noloader":     "The compatible loader is missing or failed the runtime check.",
	} {
		en[k] = v
	}
}
