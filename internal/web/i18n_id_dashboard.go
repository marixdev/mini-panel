package web

func init() {
	for k, v := range map[string]string{
		"page.dashboard":        "Ringkasan",
		"ui.operations":         "Operasional",
		"ui.protection":         "Perlindungan",
		"ui.observability":      "Pemantauan",
		"ui.system":             "Sistem",
		"ui.keys":               "Pintasan papan ketik",
		"ui.keys.single":        "Aktifkan pintasan satu tombol",
		"ui.search":             "Pencarian cepat",
		"ui.search.placeholder": "Cari halaman atau situs web…",
		"ui.search.empty":       "Tidak ada hasil yang cocok.",
		"ui.close":              "Tutup",
		"ui.open.source":        "Panel kontrol sumber terbuka",
		"ui.recent":             "Aktivitas terbaru",
		"ui.server":             "Informasi server",
		"ui.os":                 "Sistem operasi",
		"ui.view.all":           "Lihat semua",
	} {
		id[k] = v
	}
}
