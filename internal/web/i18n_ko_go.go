package web

func init() {
	for k, v := range map[string]string{
		"kind.change":      "웹사이트 유형 변경",
		"kind.target":      "새 웹사이트 유형",
		"kind.configure":   "설정",
		"kind.change.hint": "먼저 앱 파일을 준비하세요. 정적 사이트에서 전환하면 자동 배포가 중단됩니다.",
		"kind.change.port": "비워 두면 기본 소켓 또는 자동 지정 포트를 사용합니다.",

		"kind.go":      "Go / Linux 바이너리",
		"new.desc.go":  "Go 등으로 컴파일한 Linux HTTP 앱을 웹사이트 서비스로 실행합니다.",
		"new.go.entry": "웹사이트 루트 기준 실행 파일 경로입니다. 앱은 PORT 환경 변수의 포트로 127.0.0.1에서 수신합니다.",
		"go.run.hint":  "파일 관리자로 실행 파일을 올리고 웹사이트 계정에 실행 권한을 준 뒤 설정을 적용해 서비스를 시작합니다.",
	} {
		ko[k] = v
	}
}
