package web

// English text of the terminal.
func init() {
	for k, v := range map[string]string{
		"tab.terminal":              "터미널",
		"term.hint":                 "웹사이트 계정으로 로그인되어 있습니다.",
		"term.connecting":           "연결 중…",
		"term.connected":            "연결됨",
		"term.closed":               "세션 종료됨",
		"term.failed":               "연결 실패",
		"term.off":                  "먼저 다음 탭에서 이 웹사이트의 SSH/SFTP 접근을 활성화하세요:",
		"term.loginfail":            "웹사이트 계정으로 로그인할 수 없습니다. SSH/SFTP 탭에서 패널 키를 확인하세요.",
		"term.toomany":              "열린 터미널이 너무 많습니다. 일부를 닫고 다시 시도하세요.",
		"term.snippets":             "저장된 명령",
		"term.snippets.add":         "새 명령 저장",
		"term.snippets.insert":      "터미널에 삽입",
		"term.snippets.invalid":     "이름과 제어 문자가 없는 한 줄 명령을 입력하세요.",
		"term.snippets.unavailable": "서버에서 명령을 읽거나 저장할 수 없습니다.",
		"site.insights.hint":        "Google Lighthouse로 사이트를 측정합니다.",
		"site.insights.open":        "성능 테스트",
		"site.insights.mobile":      "모바일",
		"site.insights.desktop":     "데스크톱",
		"site.insights.score":       "성능 점수",

		"site.insights.error":       "Google에서 보고서를 반환하지 않았습니다.",
		"site.insights.quota":       "PageSpeed 할당량을 초과했습니다. 전용 API 키를 사용하거나 Google에서 열어 보세요.",
		"site.insights.key.error":   "Google Cloud에서 API 키와 권한을 확인하세요.",
		"site.insights.audit.error": "Lighthouse가 측정을 완료하지 못했습니다.",
		"site.insights.google":      "Google에서 PageSpeed Insights 열기",
		"site.insights.key.set":     "저장됨",
		"site.dns.hint":             "관리할 영역에 Zone Read와 DNS Edit 권한이 있는 API 토큰을 연결합니다.",
		"site.dns.error":            "Cloudflare 요청에 실패했습니다. 토큰과 레코드를 확인하세요.",
		"page.cloudflare-dns":       "Cloudflare DNS",
		"site.dns.legacy":           "기존 웹사이트 연결 사용",
		"site.dns.open":             "영역 열기",
		"site.dns.connect":          "Cloudflare 연결",
		"site.dns.disconnect":       "연결 해제",
		"site.dns.add":              "DNS 레코드 추가",
		"site.dns.value":            "값",
		"site.dns.priority":         "우선순위",
		"site.dns.confirm":          "삭제 확인",
		"term.history.notice":       "관리자는 Bash 명령을 최대 72시간 동안 볼 수 있습니다.",
		"term.history":              "명령 기록",
		"term.history.retention":    "최근 72시간의 Bash 명령입니다. 시간은 UTC입니다.",
		"term.history.empty":        "기록된 명령이 없습니다.",
		"term.history.error":        "기록을 읽을 수 없습니다.",
	} {
		ko[k] = v
	}
}
