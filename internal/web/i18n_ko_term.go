package web

// English text of the terminal.
func init() {
	for k, v := range map[string]string{
		"tab.terminal":              "터미널",
		"term.hint":                 "웹사이트 계정으로 로그인되어 있습니다. 패널은 여기서 입력하거나 보는 내용을 저장하지 않습니다.",
		"term.connecting":           "연결 중…",
		"term.connected":            "연결됨",
		"term.closed":               "세션 종료됨",
		"term.failed":               "연결 실패",
		"term.off":                  "먼저 다음 탭에서 이 웹사이트의 SSH/SFTP 접근을 활성화하세요:",
		"term.loginfail":            "웹사이트 계정으로 로그인할 수 없습니다. SSH/SFTP 탭에서 패널 키를 확인하세요.",
		"term.toomany":              "열린 터미널이 너무 많습니다. 일부를 닫고 다시 시도하세요.",
		"term.snippets":             "저장된 명령",
		"term.snippets.hint":        "이 웹사이트와 패널 계정용으로 브라우저에 저장됩니다. 셸 프롬프트에 삽입하고 확인한 후 Enter를 누르세요.",
		"term.snippets.insert":      "터미널에 삽입",
		"term.snippets.invalid":     "이름과 제어 문자가 없는 한 줄 명령을 입력하세요.",
		"term.snippets.unavailable": "브라우저에서 명령을 읽거나 저장할 수 없습니다.",
	} {
		ko[k] = v
	}
}
