package web

func init() {
	for k, v := range map[string]string{
		"ioncube.unavailable":  "ionCube недоступен",
		"ioncube.selection":    "PHP можно использовать без ionCube. Если он нужен приложению, выберите совместимую версию.",
		"ioncube.current":      "ionCube Loader недоступен для PHP %s.",
		"ioncube.php80":        "Совместимый загрузчик PHP 8.0 не включён.",
		"ioncube.alpinearm":    "Совместимый загрузчик Alpine ARM64 (musl) не включён.",
		"ioncube.alpinelegacy": "Совместимый загрузчик Alpine для PHP 5.6 или 7.0 не включён.",
		"ioncube.elarm":        "Старый загрузчик ARM64 несовместим с SELinux enforcing в EL9/10.",
		"ioncube.noloader":     "Совместимый загрузчик отсутствует или не прошёл проверку выполнения.",
	} {
		ru[k] = v
	}
}
