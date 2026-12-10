package web

func init() {
	for k, v := range map[string]string{
		"page.dashboard":        "Genel bakış",
		"ui.operations":         "İşlemler",
		"ui.protection":         "Koruma",
		"ui.observability":      "İzleme",
		"ui.system":             "Sistem",
		"ui.keys":               "Klavye kısayolları",
		"ui.keys.single":        "Tek tuşlu kısayolları etkinleştir",
		"ui.search":             "Hızlı arama",
		"ui.search.placeholder": "Sayfa veya web sitesi bul…",
		"ui.search.empty":       "Eşleşen sonuç yok.",
		"ui.close":              "Kapat",
		"ui.open.source":        "Açık kaynaklı kontrol paneli",
		"ui.recent":             "Son etkinlikler",
		"ui.server":             "Sunucu bilgileri",
		"ui.os":                 "İşletim sistemi",
		"ui.view.all":           "Tümünü göster",
	} {
		tr[k] = v
	}
}
