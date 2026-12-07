package web

// English text of the shell of every page: the name, the navigation, the sign-in form and the errors of the first-run page.
func init() {
	for k, v := range map[string]string{
		"app.name":         "Mini Panel",
		"theme.toggle":     "Açık/koyu temayı değiştir",
		"nav.main":         "Ana gezinme",
		"nav.skip":         "İçeriğe geç",
		"login.title":      "Oturum aç",
		"login.wrong":      "Kullanıcı adı veya parola hatalı.",
		"login.locked":     "Çok fazla başarısız deneme. %d saniye sonra tekrar deneyin.",
		"page.login":       "Oturum aç",
		"page.setup":       "Mini Panel'i kur",
		"page.notfound":    "Sayfa bulunamadı",
		"setup.err.user":   "Geçersiz kullanıcı adı. Küçük harf, rakam, tire veya alt çizgi kullanın ve bir harfle başlayın.",
		"setup.err.short":  "Parola en az %d karakter içermelidir.",
		"setup.err.long":   "Parola çok uzun (en fazla 256 karakter).",
		"setup.err.match":  "Parolalar eşleşmiyor.",
		"setup.err.hash":   "Parola karma değerine dönüştürülemedi. Lütfen tekrar deneyin.",
		"setup.err.nosave": "Hesap kaydedilemiyor: hesap depolaması yapılandırılmamış.",
		"setup.err.write":  "Hesap kaydedilemedi: %s",
	} {
		tr[k] = v
	}
}
