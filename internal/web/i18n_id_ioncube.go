package web

func init() {
	for k, v := range map[string]string{
		"ioncube.unavailable":  "ionCube tidak tersedia",
		"ioncube.selection":    "PHP tetap dapat digunakan tanpa ionCube. Pilih versi yang kompatibel jika aplikasi membutuhkannya.",
		"ioncube.current":      "ionCube Loader tidak tersedia untuk PHP %s.",
		"ioncube.php80":        "Loader PHP 8.0 yang kompatibel tidak disertakan.",
		"ioncube.alpinearm":    "Loader Alpine ARM64 (musl) yang kompatibel tidak disertakan.",
		"ioncube.alpinelegacy": "Loader Alpine untuk PHP 5.6 atau 7.0 yang kompatibel tidak disertakan.",
		"ioncube.elarm":        "Loader ARM64 lama tidak kompatibel dengan SELinux enforcing pada EL9/10.",
		"ioncube.noloader":     "Loader yang kompatibel tidak ada atau gagal pemeriksaan runtime.",
	} {
		id[k] = v
	}
}
