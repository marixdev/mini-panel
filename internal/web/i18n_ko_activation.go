package web

func init() {
	for k, v := range map[string]string{
		"page.activation":         "Mini Panel 활성화",
		"activation.description":  "이 VPS를 Mini Panel Community 계정에 연결합니다.",
		"activation.active":       "활성화됨",
		"activation.servers":      "내 서버",
		"activation.instructions": "코드를 복사하고 Community 계정에서 확인한 후 활성화 상태를 확인하세요.",
		"activation.link":         "Community 활성화 페이지 열기",
		"activation.poll":         "활성화 확인",
		"activation.privacy":      "운영 체제와 보호된 서버 IP 식별자만 사용합니다. 로컬 비밀번호나 웹사이트 데이터는 전송하지 않습니다.",
		"activation.begin":        "무료 활성화 시작",
		"activation.unavailable":  "현재 활성화할 수 없습니다. 다시 시도하세요.",
		"activation.expired":      "활성화 코드가 만료되었습니다. 다시 시작하세요.",
	} {
		ko[k] = v
	}
}
