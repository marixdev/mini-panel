package web

// English text of the sign-in, first-run and not-found pages.
func init() {
	for k, v := range map[string]string{
		"notfound.description":     "Bu adres mevcut değil veya değişmiş. URL'yi kontrol edin ya da ana sayfaya dönün.",
		"setup.description":        "Bu, Mini Panel'e giriş yapmak için kullanılan tek hesaptır. Kullanıcı adınızı ve parolanızı seçin.",
		"setup.password.hint":      "En az 12 karakter. Bir parola cümlesi kullanabilirsiniz.",
		"login.code.hint":          "Kimlik doğrulama uygulamanızdaki 6 haneli kodu girin.",
		"login.description":        "Devam etmek için yönetici hesabınızı kullanın.",
		"notfound.document.title":  "Sayfa bulunamadı - Mini Panel",
		"setup.username.hint":      "yalnızca küçük harf, rakam ve tire",
		"setup.submit":             "Hesap oluştur ve giriş yap",
		"notfound.heading":         "Bu sayfa bulunamadı",
		"login.document.title":     "Giriş yap - Mini Panel",
		"setup.heading":            "Hesabınızı oluşturun.",
		"foot.cpu":                 "%s CPU",
		"foot.ram":                 "%s RAM",
		"login.heading":            "Panelinize giriş yapın.",
		"setup.document.title":     "Mini Panel'i kur",
		"notfound.back":            "Geri dön",
		"setup.badge":              "İLK KURULUM",
		"login.code.heading":       "Doğrulama kodunuzu girin.",
		"setup.password.confirm":   "Parolayı onayla",
		"setup.locked":             "Bu sayfayı kurulumun sonunda yazdırılan kurulum bağlantısıyla açın. Bağlantıya artık sahip değilseniz sunucuya SSH ile giriş yapın ve şunu çalıştırın:",
		"setup.locked.hint":        "Bağlantı yalnızca ilk hesap oluşturulana kadar çalışır.",
		"notfound.home":            "Ana sayfaya git",
		"auth.username":            "Kullanıcı adı",
		"auth.password.show.label": "Parolayı göster",
		"auth.skip":                "Forma geç",
		"auth.code":                "Doğrulama kodu",
		"auth.signin":              "Giriş yap",
		"auth.confirm":             "Onayla",
		"auth.password":            "Parola",
		"auth.password.show":       "Göster",
		"auth.password.hide":       "Gizle",
		"language.label":           "Dil",
	} {
		tr[k] = v
	}
}
