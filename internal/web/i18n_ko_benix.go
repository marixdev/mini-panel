package web

func init() {
	for k, v := range map[string]string{
		"kind.go":      "Go / Linux 바이너리",
		"new.desc.go":  "Go 등으로 컴파일한 Linux HTTP 앱을 웹사이트 서비스로 실행합니다.",
		"new.go.entry": "웹사이트 루트 기준 실행 파일 경로입니다. 앱은 PORT 환경 변수의 포트로 127.0.0.1에서 수신합니다.",
		"go.run.hint":  "파일 관리자로 실행 파일을 올리고 웹사이트 계정에 실행 권한을 준 뒤 설정을 적용해 서비스를 시작합니다.",
		"page.benix":   "Benix",
		"benix.intro":  "GitHub에서 Benix %s을 설치합니다. 웹사이트와 API는 같은 도메인을 사용합니다.",
		"benix.deploy": "Benix 배포",
		"benix.apply":  "적용 및 재시작",
		"benix.empty":  "설정된 Benix 웹사이트가 없습니다.",
		"benix.dns":    "도메인을 이 서버로 연결한 후 웹사이트의 SSL 탭에서 인증서를 발급하세요.",
	} {
		ko[k] = v
	}
}
