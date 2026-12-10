package web

func init() {
	for k, v := range map[string]string{
		"page.dashboard":        "개요",
		"ui.operations":         "운영",
		"ui.protection":         "보호",
		"ui.observability":      "모니터링",
		"ui.system":             "시스템",
		"ui.keys":               "키보드 단축키",
		"ui.keys.single":        "한 키 단축키 사용",
		"ui.search":             "빠른 검색",
		"ui.search.placeholder": "페이지 또는 웹사이트 찾기…",
		"ui.search.empty":       "일치하는 결과가 없습니다.",
		"ui.close":              "닫기",
		"ui.open.source":        "오픈 소스 제어판",
		"ui.recent":             "최근 활동",
		"ui.server":             "서버 정보",
		"ui.os":                 "운영 체제",
		"ui.view.all":           "모두 보기",
	} {
		ko[k] = v
	}
}
