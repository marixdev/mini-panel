package web

func init() {
	for k, v := range map[string]string{
		"ioncube.unavailable":  "Hindi available ang ionCube",
		"ioncube.selection":    "Magagamit pa rin ang PHP nang walang ionCube. Pumili ng compatible na bersyon kung kailangan ito ng application.",
		"ioncube.current":      "Hindi available ang ionCube Loader para sa PHP %s.",
		"ioncube.php80":        "Walang kasamang compatible na PHP 8.0 loader.",
		"ioncube.alpinearm":    "Walang kasamang compatible na Alpine ARM64 (musl) loader.",
		"ioncube.alpinelegacy": "Walang kasamang compatible na Alpine loader para sa PHP 5.6 o 7.0.",
		"ioncube.elarm":        "Hindi compatible ang lumang ARM64 loader sa SELinux enforcing sa EL9/10.",
		"ioncube.noloader":     "Wala ang compatible na loader o nabigo ito sa runtime check.",
	} {
		fil[k] = v
	}
}
