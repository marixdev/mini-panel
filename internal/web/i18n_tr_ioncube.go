package web

func init() {
	for k, v := range map[string]string{
		"ioncube.unavailable":  "ionCube kullanılamıyor",
		"ioncube.selection":    "PHP, ionCube olmadan kullanılabilir. Uygulamanız gerektiriyorsa uyumlu bir sürüm seçin.",
		"ioncube.current":      "PHP %s için ionCube Loader kullanılamıyor.",
		"ioncube.php80":        "Uyumlu PHP 8.0 yükleyicisi pakete dahil değil.",
		"ioncube.alpinearm":    "Uyumlu Alpine ARM64 (musl) yükleyicisi pakete dahil değil.",
		"ioncube.alpinelegacy": "PHP 5.6 veya 7.0 için uyumlu Alpine yükleyicisi dahil değil.",
		"ioncube.elarm":        "Eski ARM64 yükleyicisi EL9/10 üzerinde SELinux enforcing ile uyumsuz.",
		"ioncube.noloader":     "Uyumlu yükleyici eksik veya çalışma zamanı denetimini geçemedi.",
	} {
		tr[k] = v
	}
}
