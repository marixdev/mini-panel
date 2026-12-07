package web

// English text of the Logs tab of a website.
func init() {
	for k, v := range map[string]string{
		"tab.logs":        "로그",
		"log.title":       "웹사이트 로그",
		"log.sub":         "최근 로그 줄이 표시되며 가장 최신 줄이 맨 아래에 있습니다. 읽기 전용입니다.",
		"log.kinds":       "로그 유형",
		"log.kind.access": "접근",
		"log.kind.error":  "오류",
		"log.kind.app":    "애플리케이션",
		"log.search":      "다음을 포함하는 줄만 표시",
		"log.search.ph":   "예: 404, IP 주소 또는 경로",
		"log.lines":       "줄 수",
		"log.show":        "표시",
		"log.size":        "전체 파일 크기",
		"log.matched":     "일치하는 줄",
		"log.truncated":   "큰 파일: 끝부분만 검색합니다",
		"log.view":        "로그 내용",
		"log.missing":     "%s에 아직 로그가 없습니다. 웹사이트가 첫 요청을 받으면 생성됩니다.",
		"log.empty":       "로그가 비어 있습니다.",
		"log.nomatch":     "이 로그의 끝부분에 일치하는 줄이 없습니다.",
		"log.hint":        "접근 로그에는 요청이 기록되고, 오류 로그에는 nginx 오류가 기록됩니다. Node 및 Python 애플리케이션 로그는 웹사이트 서비스에서 가져옵니다. 로그는 매일 순환되며 14개의 사본이 보관됩니다.",
		"log.err.query":   "검색어가 올바르지 않아 필터가 적용되지 않았습니다.",
	} {
		ko[k] = v
	}
}
