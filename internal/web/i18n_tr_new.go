package web

// English text of the "add a website" flow.
func init() {
	for k, v := range map[string]string{
		"page.sitenew":     "Web sitesi ekle",
		"sites.new":        "Web sitesi ekle",
		"new.title":        "Web sitesi ekle",
		"new.sub":          "Oluşturulacak web sitesinin türünü seçin.",
		"new.back":         "Geri",
		"new.create":       "Web sitesi oluştur",
		"new.desc.php":     "WordPress veya Laravel gibi bir PHP web sitesi. Her web sitesinin kendi PHP işlem havuzu vardır.",
		"new.desc.python":  "Kendi sanal ortamında hizmet olarak çalışan ve isteklerin nginx tarafından yönlendirildiği bir Python uygulaması (Flask, Django, FastAPI…).",
		"new.desc.node":    "Özel bir hizmet olarak çalışan ve isteklerin nginx tarafından yönlendirildiği bir Node.js uygulaması.",
		"new.desc.static":  "Mevcut HTML, CSS ve görsel dosyalarını sunun.",
		"new.desc.proxy":   "Tüm istekleri başka bir sunucudaki uygulama gibi başka bir adrese yönlendirin.",
		"f.hosts.hint":     "Tek bir alan adı, ör. example.com. www'yu daha sonra Genel Bakış'ta yapılandırın ve SSL sekmesinden sertifika alın.",
		"f.user":           "Web sitesi hesabı",
		"f.user.hint":      "Bu web sitesinin ana SSH/SFTP hesabı. Alan adından doldurulur; değiştirebilirsiniz.",
		"f.password":       "Hesap parolası",
		"f.password.hint":  "SSH/SFTP için kullanılır. Oluşturulduktan sonra yalnızca sonuç sayfasında bir kez görünür: kaydedin.",
		"f.password.gen":   "Yeni parola oluştur",
		"f.password.empty": "Otomatik oluşturmak için boş bırakın",
		"res.access":       "SSH/SFTP oturumu\n  sunucu:       %s\n  kullanıcı adı: %s\n  parola:       %s",
		"err.password":     "Geçersiz parola. 12–64 karakter olmalı; boşluk, tırnak işareti, ters eğik çizgi veya ters tırnak içermemelidir.",
		"err.sitename":     "Alan adından web sitesi adı türetilemedi. Alan adını kontrol edin.",
		"err.kind":         "Geçersiz web sitesi türü.",
		"err.nohosts":      "En az bir alan adı girin.",
		"err.userreserved": "%q hesap adı sistem tarafından ayrılmıştır. Başka bir ad seçin.",
		"err.userexists":   "%q hesabı bu sunucuda zaten var. Başka bir ad seçin.",
		"err.userused":     "%q hesabı zaten %q web sitesi tarafından kullanılıyor. Başka bir ad seçin.",
		"err.siteused":     "%q adında bir web sitesi zaten var.",
		"err.phpmissing":   "PHP %q yüklü değil. Şununla yükleyin: mpn plan -php <version> -apply",
		"err.nodemissing":  "Node.js %q yüklü değil. Şununla yükleyin: mpn plan -node <version> -apply",
		"new.nophp":        "Yüklü PHP sürümü yok. Şununla yükleyin: mpn plan -php 8.4 -apply",
		"new.nonode":       "Yüklü Node.js sürümü yok. Şununla yükleyin: mpn plan -node 22 -apply",
		"err.exitstatus":   "Komut başarısız oldu. Aşağıdaki sonuç ayrıntılarına bakın.",
	} {
		tr[k] = v
	}
}
