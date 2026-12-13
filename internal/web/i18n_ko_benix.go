package web

func init() {
	for k, v := range map[string]string{
		"kind.go":           "Go / Linux 바이너리",
		"new.desc.go":       "Go 등으로 컴파일한 Linux HTTP 앱을 웹사이트 서비스로 실행합니다.",
		"new.go.entry":      "웹사이트 루트 기준 실행 파일 경로입니다. 앱은 PORT 환경 변수의 포트로 127.0.0.1에서 수신합니다.",
		"go.run.hint":       "파일 관리자로 실행 파일을 올리고 웹사이트 계정에 실행 권한을 준 뒤 설정을 적용해 서비스를 시작합니다.",
		"page.benix":        "Benix",
		"benix.intro":       "GitHub에서 Benix %s을 설치합니다. 웹사이트와 API는 같은 도메인을 사용합니다.",
		"benix.deploy":      "Benix 배포",
		"benix.apply":       "적용 및 재시작",
		"benix.empty":       "설정된 Benix 웹사이트가 없습니다.",
		"benix.dns":         "도메인을 이 서버로 연결한 후 웹사이트의 SSL 탭에서 인증서를 발급하세요.",
		"benix.benchmark":   "VPS 벤치마크",
		"benix.local":       "이 VPS의 CPU, 메모리, 디스크를 측정합니다. 게시하기 전에는 결과가 현재 세션에 30분간 유지됩니다.",
		"benix.running":     "벤치마크를 실행 중입니다. 페이지가 자동으로 새로고침됩니다.",
		"benix.disk":        "디스크 성능",
		"benix.average":     "평균",
		"benix.round":       "%d회차",
		"benix.seq.write":   "순차 쓰기",
		"benix.seq.read":    "순차 읽기",
		"benix.latency":     "지연 시간",
		"benix.block":       "블록 크기",
		"benix.read.iops":   "읽기 IOPS",
		"benix.write.iops":  "쓰기 IOPS",
		"benix.read.bw":     "읽기 대역폭",
		"benix.write.bw":    "쓰기 대역폭",
		"benix.network":     "네트워크 속도",
		"benix.endpoint":    "측정 서버",
		"benix.download":    "다운로드",
		"benix.upload":      "업로드",
		"benix.run":         "벤치마크 실행",
		"benix.metric":      "지표",
		"benix.value":       "결과",
		"benix.public":      "공개 보고서 보기",
		"benix.publish":     "결과 공개",
		"benix.needs.https": "결과를 공개하려면 Benix를 배포하고 HTTPS를 사용하세요.",
		"benix.expired":     "결과가 만료되었거나 교체되었거나 이미 게시 중입니다.",
	} {
		ko[k] = v
	}
}
