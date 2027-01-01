package web

func init() {
	for k, v := range map[string]string{
		"ioncube.unavailable":  "ionCube 사용 불가",
		"ioncube.selection":    "ionCube 없이도 PHP를 사용할 수 있습니다. 앱에 필요하면 호환 버전을 선택하세요.",
		"ioncube.current":      "PHP %s의 ionCube Loader를 사용할 수 없습니다.",
		"ioncube.php80":        "PHP 8.0 호환 로더가 포함되어 있지 않습니다.",
		"ioncube.alpinearm":    "Alpine ARM64 (musl) 호환 로더가 포함되어 있지 않습니다.",
		"ioncube.alpinelegacy": "Alpine PHP 5.6 또는 7.0 호환 로더가 포함되어 있지 않습니다.",
		"ioncube.elarm":        "구형 ARM64 로더는 EL9/10의 SELinux enforcing과 호환되지 않습니다.",
		"ioncube.noloader":     "호환 로더가 없거나 런타임 검사에 실패했습니다.",
	} {
		ko[k] = v
	}
}
