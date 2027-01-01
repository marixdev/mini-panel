package web

func init() {
	for k, v := range map[string]string{
		"alpine.site.local":          "웹사이트 HTTP는 이 서버(루프백)에서만 접속할 수 있습니다.",
		"alpine.ssh.local":           "SSH/SFTP는 이 서버에서만 접속할 수 있습니다. 원격 파일 접근에는 패널의 파일 관리자 또는 터미널을 사용하세요.",
		"alpine.backup.note":         "RAM 512 MiB 이상의 프로필에서는 매일 로컬 백업을 사용할 수 있으며, 그보다 작은 프로필은 수동 백업을 사용합니다. 복원은 백업된 파일과 테이블을 덮어쓰지만 관련 없는 새 파일은 유지합니다.",
		"alpine.ssl.local":           "사용자 지정 인증서만 사용할 수 있습니다. HTTPS는 이 서버에서만 접속할 수 있으며 자동 발급 및 갱신은 지원되지 않습니다.",
		"alpine.website.unsupported": "선택한 웹사이트 유형, PHP 버전 또는 앱은 지원되지 않습니다. Alpine의 WordPress에는 네이티브 PHP 8.3–8.5가 필요합니다.",
		"alpine.webmail.local":       "웹메일은 루프백에서만 수신합니다. SSH 터널을 사용하거나 웹메일을 끈 뒤 공개 접속을 명시적으로 활성화하세요.",
		"alpine.webmail.public":      "웹메일 원격 접속 허용 (HTTPS 포트를 서버 및 제공업체 방화벽에서 허용해야 합니다)",
		"alpine.runtime.title":       "애플리케이션 런타임",
	} {
		ko[k] = v
	}
}
