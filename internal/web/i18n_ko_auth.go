package web

// English text of the sign-in, first-run and not-found pages.
func init() {
	for k, v := range map[string]string{
		"notfound.description":     "이 주소가 존재하지 않거나 변경되었습니다. URL을 확인하거나 홈페이지로 돌아가세요.",
		"setup.description":        "Mini Panel에 로그인하는 데 사용할 유일한 계정입니다. 사용자 이름과 비밀번호를 설정하세요.",
		"setup.password.hint":      "12자 이상 입력하세요. 암호 문구도 사용할 수 있습니다.",
		"login.code.hint":          "인증 앱에 표시된 6자리 코드를 입력하세요.",
		"login.description":        "관리자 계정으로 로그인하세요.",
		"notfound.document.title":  "페이지를 찾을 수 없음 - Mini Panel",
		"setup.username.hint":      "영문 소문자, 숫자, 하이픈만 사용 가능",
		"setup.submit":             "계정 만들고 로그인",
		"notfound.heading":         "페이지를 찾을 수 없습니다",
		"login.document.title":     "로그인 - Mini Panel",
		"setup.heading":            "계정 만들기",
		"foot.cpu":                 "%s CPU",
		"foot.ram":                 "%s RAM",
		"login.heading":            "패널에 로그인",
		"setup.document.title":     "Mini Panel 설정",
		"notfound.back":            "뒤로",
		"setup.badge":              "초기 설정",
		"login.code.heading":       "인증 코드 입력",
		"setup.password.confirm":   "비밀번호 확인",
		"setup.locked":             "설치가 끝날 때 표시된 설정 링크로 이 페이지를 여세요. 링크가 없으면 SSH로 서버에 접속하여 다음 명령을 실행하세요.",
		"setup.locked.hint":        "이 링크는 첫 번째 계정을 만들 때까지만 유효합니다.",
		"notfound.home":            "홈페이지로 이동",
		"auth.username":            "사용자 이름",
		"auth.password.show.label": "비밀번호 표시",
		"auth.skip":                "양식으로 이동",
		"auth.code":                "인증 코드",
		"auth.signin":              "로그인",
		"auth.confirm":             "확인",
		"auth.password":            "비밀번호",
		"auth.password.show":       "표시",
		"auth.password.hide":       "숨기기",
		"language.label":           "언어",
	} {
		ko[k] = v
	}
}
