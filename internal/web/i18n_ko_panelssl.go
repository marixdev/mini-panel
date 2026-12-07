package web

// English text of the certificate card of the security page: the certificate of the panel and of the database browser, which share one.
func init() {
	for k, v := range map[string]string{
		"psl.title":            "패널 SSL 인증서",
		"psl.sub":              "패널과 phpMyAdmin은 하나의 인증서를 공유하므로, 도메인으로 접속할 때 두 포트 모두에서 브라우저 경고가 사라집니다.",
		"psl.mode.selfsigned":  "자체 서명",
		"psl.mode.letsencrypt": "Let's Encrypt",
		"psl.mode.custom":      "사용자 지정 인증서",
		"psl.selfsigned.d":     "패널이 자체 서명 인증서를 사용하고 있어 브라우저 경고가 표시됩니다. 도메인을 이 서버로 연결한 후 아래에서 인증서를 발급하세요.",
		"psl.domain":           "도메인",
		"psl.urls":             "접속 주소",
		"psl.panel":            "패널",
		"psl.pma":              "phpMyAdmin",
		"psl.notcover":         "현재 인증서는 이 도메인을 포함하지 않습니다.",
		"psl.auto":             "Let's Encrypt이며, 웹사이트 갱신 타이머를 사용해 만료 30일 전에 자동으로 갱신됩니다.",
		"psl.manual":           "사용자 지정 인증서는 자동으로 갱신되지 않습니다. 만료 전에 교체하세요.",
		"psl.le.title":         "Let's Encrypt로 발급",
		"psl.le.desc":          "무료입니다. 패널이 DNS를 확인하고, 검증을 위해 80번 포트에 nginx 서버 블록을 열어 두 포트용 인증서를 설치합니다.",
		"psl.le.btn":           "인증서 발급",
		"psl.le.replace":       "재발급",
		"psl.le.hint":          "도메인의 A 레코드를 %s로 지정하고, 공급업체 방화벽을 포함하여 80번 포트를 인터넷에 개방하세요. 패널에는 별도의 도메인을 사용하세요.",
		"psl.own.title":        "사용자 지정 인증서 사용",
		"psl.own.desc":         "위 도메인을 포함하는 구매했거나 외부에서 발급받은 인증서를 붙여 넣으세요.",
		"psl.own.btn":          "인증서 설치",
		"psl.relogin":          "변경 후에는 새 도메인으로 패널에 접속하여 다시 로그인하세요. 세션은 원래 주소에 연결되어 있습니다.",
		"psl.off.title":        "자체 서명 인증서로 되돌리기",
		"psl.off.warn":         "이 도메인에서는 패널이 더 이상 응답하지 않습니다. 자체 서명 인증서를 사용하는 IP로는 계속 접속할 수 있습니다.",
		"psl.off.btn":          "자체 서명 인증서 사용",
		"psl.fail":             "작업이 완료되지 않았습니다",
		"psl.err.domain":       "점이 포함된 소문자 도메인을 입력하세요(예: panel.example.com). IP 주소는 지원되지 않습니다.",
		"psl.err.nokey":        "인증서의 개인 키를 붙여넣으세요.",
		"psl.err.site":         "이 도메인은 웹사이트에서 사용 중입니다. 패널에는 별도의 이름을 사용하세요(예: panel.example.com).",
		"psl.err.dns":          "이 도메인이 이 서버를 가리키지 않습니다. A 레코드를 확인한 후 몇 분 뒤에 다시 시도하세요.",
		"act.psl.le":           "패널용 Let's Encrypt 인증서 발급",
		"act.psl.custom":       "패널용 사용자 지정 인증서 설치",
		"act.psl.off":          "패널 자체 서명 인증서 복원",
	} {
		ko[k] = v
	}
}
