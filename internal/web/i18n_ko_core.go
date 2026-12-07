package web

// English text of the shell of every page: the name, the navigation, the sign-in form and the errors of the first-run page.
func init() {
	for k, v := range map[string]string{
		"app.name":         "Mini Panel",
		"theme.toggle":     "밝은 테마/어두운 테마 전환",
		"nav.main":         "기본 탐색",
		"nav.skip":         "본문으로 이동",
		"login.title":      "로그인",
		"login.wrong":      "사용자 이름이나 비밀번호가 올바르지 않습니다.",
		"login.locked":     "로그인 시도 횟수를 초과했습니다. %d초 후 다시 시도하세요.",
		"page.login":       "로그인",
		"page.setup":       "Mini Panel 설정",
		"page.notfound":    "페이지를 찾을 수 없음",
		"setup.err.user":   "사용자 이름이 올바르지 않습니다. 소문자, 숫자, 하이픈, 밑줄을 사용하고 문자로 시작하세요.",
		"setup.err.short":  "비밀번호는 최소 %d자 이상이어야 합니다.",
		"setup.err.long":   "비밀번호가 너무 깁니다(최대 256자).",
		"setup.err.match":  "비밀번호가 일치하지 않습니다.",
		"setup.err.hash":   "비밀번호를 해시할 수 없습니다. 다시 시도하세요.",
		"setup.err.nosave": "계정을 저장할 수 없습니다. 계정 저장소가 구성되지 않았습니다.",
		"setup.err.write":  "계정을 저장할 수 없습니다: %s",
	} {
		ko[k] = v
	}
}
