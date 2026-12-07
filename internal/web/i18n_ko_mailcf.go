package web

// English text of the page that adds the DNS records of a mail domain to Cloudflare.
func init() {
	for k, v := range map[string]string{
		"page.emailcf":          "Cloudflare로 DNS 추가",
		"act.mail.cf":           "메일 도메인 %s의 DNS 레코드를 Cloudflare에 추가",
		"mail.cf.btn":           "Cloudflare로 DNS 추가",
		"mail.cf.back":          "이메일로 돌아가기",
		"mail.cf.title":         "Cloudflare에 DNS 레코드 추가",
		"mail.cf.sub":           "도메인 %s은(는) Cloudflare 네임서버를 사용합니다. 아래 레코드를 패널이 대신 추가할 수 있습니다.",
		"mail.cf.recs":          "추가할 레코드",
		"mail.cf.hostnote":      "메일 호스트 이름 %s에 A 레코드가 없고 이 서버에 공인 IP가 있으면 프록시되지 않은 A 레코드도 추가됩니다. 기존 레코드는 유지됩니다.",
		"mail.cf.token.title":   "패널이 이 도메인의 DNS를 편집하도록 허용",
		"mail.cf.step1.a":       "Cloudflare의 API 토큰 생성 페이지를 여세요:",
		"mail.cf.step2":         "토큰 만들기를 선택한 다음 Edit zone DNS 템플릿을 선택하세요.",
		"mail.cf.step3":         "Zone Resources에서 영역 %s을(를) 선택하세요. 필요한 권한: Zone · DNS · Edit 및 Zone · Zone · Read.",
		"mail.cf.step4":         "토큰을 만들고 아래에 붙여넣으세요. 사용 후에는 Cloudflare에서 삭제하세요.",
		"mail.cf.token":         "API 토큰",
		"mail.cf.token.hint":    "이 작업에만 사용되며 서버에 저장되지 않습니다.",
		"mail.cf.add":           "레코드 추가",
		"mail.cf.zone":          "영역: %s",
		"mail.cf.st.added":      "추가됨",
		"mail.cf.st.exists":     "이미 있음",
		"mail.cf.st.conflict":   "기존 레코드와 충돌",
		"mail.cf.st.failed":     "실패",
		"mail.cf.nohostip":      "공용 IP가 감지되지 않아 %s의 A 레코드를 추가하지 않았습니다. 직접 추가하세요.",
		"mail.cf.conflict":      "충돌하는 레코드가 이미 있습니다. 패널은 해당 레코드를 덮어쓰거나 삭제하지 않습니다. Cloudflare에서 직접 확인하고 변경하세요.",
		"mail.cf.err.token":     "API 토큰이 올바르지 않습니다. 영문자, 숫자, 밑줄, 하이픈을 사용해 20~128자로 입력하세요.",
		"mail.cf.err.nodomain":  "이 도메인은 메일 서버에 추가되지 않았습니다.",
		"mail.cf.err.badtoken":  "Cloudflare에서 이 API 토큰을 거부했습니다. 토큰을 확인하세요.",
		"mail.cf.err.noperm":    "토큰 권한이 부족합니다. 해당 영역에 Zone · DNS · Edit 및 Zone · Zone · Read 권한을 부여하세요.",
		"mail.cf.err.nozone":    "이 토큰으로는 해당 도메인의 영역에 접근할 수 없습니다. 토큰을 만들 때 올바른 영역을 선택하세요.",
		"mail.cf.err.ratelimit": "Cloudflare 요청 한도에 도달했습니다. 1분 후 다시 시도하세요.",
		"mail.cf.err.network":   "이 서버에서 Cloudflare에 연결할 수 없습니다.",
		"mail.cf.err.off":       "먼저 메일 서버를 활성화하세요.",
	} {
		ko[k] = v
	}
}
