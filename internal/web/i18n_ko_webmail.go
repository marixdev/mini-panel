package web

// English text of the web mail card of a website.
func init() {
	for k, v := range map[string]string{
		"act.webmail":  "웹사이트 %s의 웹메일 변경",
		"wm.title":     "이 도메인의 웹메일",
		"wm.sub":       "이 웹사이트의 /webmail/ 경로에서 메일을 읽고 보낼 수 있습니다. 별도의 도메인이나 인증서가 필요 없습니다. 서브도메인에서도 작동합니다.",
		"wm.on":        "사용",
		"wm.off":       "사용 안 함",
		"wm.btn.on":    "웹메일 사용",
		"wm.btn.off":   "웹메일 사용 안 함",
		"wm.note":      "어떤 도메인에서든 전체 이메일 주소와 사서함 비밀번호로 로그인하세요. 웹메일은 웹사이트와 동일한 출처를 공유하므로 웹사이트의 취약점으로 인해 메일이 공격자에게 노출될 수 있습니다. 신뢰할 수 있는 웹사이트에서만 사용하세요.",
		"wm.needs.ssl": "먼저 이 웹사이트의 SSL을 활성화하세요. 보안되지 않은 연결에서는 비밀번호를 입력해서는 안 됩니다.",
		"wm.custom":    "이 웹사이트는 사용자 지정 vHost를 사용합니다. /webmail/ 구성을 수동으로 추가하세요.",
		"wm.err.ssl":   "먼저 SSL을 활성화하세요. 웹메일은 HTTPS가 필요합니다.",
		"wm.err.off":   "먼저 이메일 페이지에서 메일 서버와 웹메일을 활성화하세요.",
		"wm.err.old":   "설치된 웹메일 버전은 /webmail/을 지원하지 않습니다. 이메일 페이지에서 웹메일을 비활성화한 후 다시 활성화하여 업데이트하세요.",
	} {
		ko[k] = v
	}
}
