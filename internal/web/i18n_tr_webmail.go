package web

// English text of the web mail card of a website.
func init() {
	for k, v := range map[string]string{
		"act.webmail":  "%s web sitesi için web postasını değiştir",
		"wm.title":     "Bu alan adında web postası",
		"wm.sub":       "Bu web sitesinin /webmail/ yolunda e-posta okuyun ve gönderin. Ek alan adı veya sertifika gerekmez. Alt alan adlarında da çalışır.",
		"wm.on":        "Etkin",
		"wm.off":       "Devre dışı",
		"wm.btn.on":    "Web postasını etkinleştir",
		"wm.btn.off":   "Web postasını devre dışı bırak",
		"wm.note":      "Herhangi bir alan adından tam e-posta adresiniz ve posta kutusu parolanızla oturum açın. Web postası web sitesiyle aynı kaynağı paylaşır: web sitesindeki güvenlik açıkları postaları saldırganın eline geçirebilir. Yalnızca güvenilir web sitelerinde etkinleştirin.",
		"wm.needs.ssl": "Önce bu web sitesi için SSL'i etkinleştirin; parolalar güvenli olmayan bir bağlantı üzerinden girilmemelidir.",
		"wm.custom":    "Bu web sitesi özel bir vHost kullanıyor. /webmail/ yapılandırmasını elle ekleyin.",
		"wm.err.ssl":   "Önce SSL'i etkinleştirin: web postası HTTPS gerektirir.",
		"wm.err.off":   "Önce E-posta sayfasından posta sunucusunu ve web postasını etkinleştirin.",
		"wm.err.old":   "Yüklü web postası sürümü /webmail/ yolunu desteklemiyor. Güncellemek için E-posta sayfasından web postasını devre dışı bırakıp yeniden etkinleştirin.",
	} {
		tr[k] = v
	}
}
