package web

func init() {
	for k, v := range map[string]string{
		"page.support":        "지원 센터",
		"support.activate":    "지원을 이용하려면 Mini Panel을 활성화하세요.",
		"support.unavailable": "현재 지원을 이용할 수 없습니다. 다시 시도하세요.",
		"support.staff":       "지원 팀",
		"support.you":         "나",
		"support.reply":       "답변",
		"support.privacy":     "비밀번호, 개인 키 또는 민감한 웹사이트 데이터를 포함하지 마세요.",
		"support.send":        "보내기",
		"support.new":         "새 티켓",
		"support.subject":     "제목",
		"support.message":     "문제 설명",
		"support.tickets":     "내 티켓",
		"support.empty":       "아직 티켓이 없습니다.",
	} {
		ko[k] = v
	}
}
