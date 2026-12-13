package web

func init() {
	for k, v := range map[string]string{
		"kind.go":           "Go / Linux ikili dosyası",
		"new.desc.go":       "Go veya başka bir dilde derlenmiş Linux HTTP uygulamasını site hizmeti olarak çalıştırın.",
		"new.go.entry":      "Site kökü içindeki yürütülebilir dosyanın yolu. Uygulama 127.0.0.1 adresinde PORT ortam değişkenindeki bağlantı noktasını dinler.",
		"go.run.hint":       "Dosyayı Dosya Yöneticisi ile yükleyin, site hesabına çalıştırma izni verin ve ayarları uygulayarak hizmeti başlatın.",
		"page.benix":        "Benix",
		"benix.intro":       "GitHub’dan Benix %s sürümünü kurun. Site ve API aynı alan adını kullanır.",
		"benix.deploy":      "Benix’i dağıt",
		"benix.apply":       "Uygula ve yeniden başlat",
		"benix.empty":       "Henüz bir Benix sitesi yapılandırılmadı.",
		"benix.dns":         "Alan adını bu sunucuya yönlendirin ve sitenin SSL sekmesinde bir sertifika alın.",
		"benix.benchmark":   "VPS performans testi",
		"benix.local":       "Bu VPS’nin işlemci, bellek ve disk performansını ölçün. Yayımlanmazsa sonuç bu oturumda 30 dakika kalır.",
		"benix.running":     "Performans testi çalışıyor. Sayfa otomatik yenilenir.",
		"benix.disk":        "Disk performansı",
		"benix.average":     "Ortalama",
		"benix.round":       "Tur %d",
		"benix.seq.write":   "Sıralı yazma",
		"benix.seq.read":    "Sıralı okuma",
		"benix.latency":     "Gecikme",
		"benix.block":       "Blok boyutu",
		"benix.read.iops":   "Okuma IOPS",
		"benix.write.iops":  "Yazma IOPS",
		"benix.read.bw":     "Okuma bant genişliği",
		"benix.write.bw":    "Yazma bant genişliği",
		"benix.network":     "Ağ hızı",
		"benix.endpoint":    "Test sunucusu",
		"benix.download":    "İndirme",
		"benix.upload":      "Yükleme",
		"benix.run":         "Testi çalıştır",
		"benix.metric":      "Ölçüm",
		"benix.value":       "Sonuç",
		"benix.public":      "Herkese açık raporu aç",
		"benix.publish":     "Sonucu yayımla",
		"benix.needs.https": "Sonucu yayımlamak için Benix’i dağıtıp HTTPS’yi etkinleştirin.",
		"benix.expired":     "Sonucun süresi doldu, sonuç değiştirildi veya zaten yayımlanıyor.",
	} {
		tr[k] = v
	}
}
