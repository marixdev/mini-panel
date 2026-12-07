package web

// English text of the vHost tab.
func init() {
	for k, v := range map[string]string{
		"tab.vhost":        "vHost",
		"vh.title":         "웹사이트 nginx 설정",
		"vh.sub":           "이 웹사이트의 nginx 서버 블록을 직접 편집합니다. 패널은 로드하기 전에 nginx -t를 실행합니다.",
		"vh.custom.badge":  "사용자 지정 구성",
		"vh.default.badge": "패널 생성",
		"vh.custom.warn":   "이 웹사이트는 사용자 지정 구성을 사용합니다. 기본값을 복원하기 전까지 도메인, SSL 및 리디렉션 변경은 거부됩니다. Let's Encrypt 갱신은 계속 작동합니다.",
		"vh.default.hint":  "패널은 웹사이트의 도메인, SSL 및 설정을 기반으로 이 구성을 생성합니다. 편집 내용을 저장하면 웹사이트가 사용자 지정 버전으로 전환됩니다.",
		"vh.text":          "구성",
		"vh.hint":          "최대 %d KB. nginx -t가 실패하면 실행 중인 구성이 유지됩니다.",
		"vh.hint.ssl":      "SSL이 활성화되어 있습니다. Let's Encrypt가 인증서를 갱신할 수 있도록 location /.well-known/acme-challenge/를 유지하세요.",
		"vh.save":          "저장 및 적용",
		"vh.reset.title":   "기본 구성 복원",
		"vh.reset.warn":    "사용자 지정 구성이 삭제되고 현재 설정에서 다시 생성됩니다. 먼저 편집 내용을 다른 곳에 복사해 두세요.",
		"vh.reset.btn":     "기본값 복원",
		"act.vhost.save":   "웹사이트 %s의 nginx 구성 저장",
		"act.vhost.reset":  "웹사이트 %s의 nginx 구성 초기화",
		"vh.fail":          "구성이 저장되지 않았습니다",
		"vh.err.check":     "잘못된 구성: %s.",
		"vh.err.nginx":     "적용할 수 없습니다. 실행 중인 구성은 유지되었습니다. 아래 nginx 오류를 확인하세요.",
		"vh.err.custom":    "웹사이트가 사용자 지정 nginx 구성을 사용하는 동안에는 이 작업을 사용할 수 없습니다. 먼저 vHost 탭에서 기본값을 복원하세요.",
	} {
		ko[k] = v
	}
}
