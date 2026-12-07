package web

// English text of the Logs tab of a website.
func init() {
	for k, v := range map[string]string{
		"tab.logs":        "Günlükler",
		"log.title":       "Web sitesi günlükleri",
		"log.sub":         "En son günlük satırları, en yenisi en altta. Salt okunur.",
		"log.kinds":       "Günlük türü",
		"log.kind.access": "Erişim",
		"log.kind.error":  "Hata",
		"log.kind.app":    "Uygulama",
		"log.search":      "Yalnızca şunu içeren satırları göster",
		"log.search.ph":   "ör. 404, bir IP adresi veya bir yol",
		"log.lines":       "Satır sayısı",
		"log.show":        "Göster",
		"log.size":        "Dosyanın tam boyutu",
		"log.matched":     "Eşleşen satırlar",
		"log.truncated":   "Büyük dosya: yalnızca sonunda aranıyor",
		"log.view":        "Günlük içeriği",
		"log.missing":     "%s konumunda henüz günlük yok. Web sitesi ilk isteğini aldığında oluşturulur.",
		"log.empty":       "Günlük boş.",
		"log.nomatch":     "Bu günlüğün sonunda eşleşen satır yok.",
		"log.hint":        "Erişim günlükleri istekleri, hata günlükleri nginx hatalarını kaydeder. Node ve Python uygulama günlükleri web sitesi hizmetinden gelir. Günlükler günlük olarak döndürülür ve 14 kopya saklanır.",
		"log.err.query":   "Geçersiz arama metni; filtre uygulanmadı.",
	} {
		tr[k] = v
	}
}
