package web

// English text of the site list button and the cards at the end of the Overview tab.
func init() {
	for k, v := range map[string]string{
		"sites.manage": "관리",
		"ov.del.title": "웹사이트 삭제",
		"ov.del.d":     "이 웹사이트의 파일, 데이터베이스, 시스템 계정 및 설정을 영구적으로 삭제합니다. 이 작업은 되돌릴 수 없습니다.",
		"ov.del.btn":   "웹사이트 삭제",
		"ps.title":     "웹사이트 가속",
		"ps.sub":       "코드를 변경하지 않고도 서버에서 HTML, CSS, JS를 자동으로 압축하고 이미지를 최적화하여 페이지를 더 빠르게 만듭니다.",
		"ps.on":        "사용 중",
		"ps.off":       "사용 안 함",
		"ps.gzip":      "브라우저로 보내기 전에 HTML, CSS, JS를 최소화하고 압축",
		"ps.cache":     "이미지를 최적화하고 변환(PNG→JPEG/WebP)하여 크기 줄이기",
		"ps.btn.on":    "가속 사용",
		"ps.btn.off":   "가속 사용 안 함",
		"ps.note":      "최적화된 파일은 캐시됩니다. 첫 요청은 느릴 수 있으며 이후 요청은 더 빠릅니다.",
		"ps.custom":    "이 웹사이트는 vHost 탭의 사용자 지정 nginx 설정을 사용합니다. 해당 설정에 pagespeed 지시문을 추가하거나 기본 설정으로 복원하세요.",
		"act.speed":    "웹사이트 %s의 가속 설정 변경",
	} {
		ko[k] = v
	}
}
