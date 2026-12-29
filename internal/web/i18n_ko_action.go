package web

func init() {
	for k, v := range map[string]string{
		"action.group.site_extensions": "PHP 확장 변경",
		"page.action2fa":               "작업 확인",
		"action.title":                 "작업 보호",
		"action.scope":                 "보호 범위",
		"action.login":                 "로그인만",
		"action.advanced":              "로그인 및 선택한 작업",
		"action.choose":                "보호할 작업",
		"action.scopehint":             "새 코드가 필요한 작업을 선택하세요. 기존 권한은 계속 적용됩니다.",
		"action.fresh":                 "새 코드를 사용하세요. 이미 사용한 코드는 재사용할 수 없습니다.",
		"action.save":                  "보호 설정 저장",
		"action.saved":                 "작업 보호가 저장되었습니다",
		"action.invalid":               "유효한 보호 범위와 하나 이상의 작업을 선택하세요.",
		"action.expired":               "확인이 만료되었거나 유효하지 않습니다. 작업을 다시 시작하세요.",
		"action.locked":                "시도 또는 대기 중인 작업이 너무 많습니다. 나중에 다시 시도하세요.",
		"action.wrong":                 "잘못되었거나 이미 사용한 코드입니다. 다음 코드를 기다리세요.",
		"action.confirmhint":           "코드를 입력하기 전에 작업을 검토하세요. 확인은 2분 후 만료됩니다.",
		"action.confirm":               "확인하고 계속",
		"action.group.site_create":     "웹사이트 생성",
		"action.group.site_delete":     "웹사이트 삭제",
		"action.group.site_kind":       "웹사이트 유형 변경",
		"action.group.db_delete":       "데이터베이스 삭제",
		"action.group.db_password":     "데이터베이스 비밀번호 변경",
		"action.group.backup_restore":  "백업 복원",
		"action.group.vhost":           "Nginx 구성 편집",
		"action.group.terminal":        "터미널 열기",
		"action.group.ssh":             "SSH/SFTP 접근 관리",
		"action.group.users":           "사용자 계정 및 권한 관리",
		"action.group.password":        "계정 비밀번호 변경",
		"action.group.security":        "보안 설정 변경",
		"action.group.services":        "서비스 관리",
		"action.group.update":          "Mini Panel 업데이트",
		"action.group.uninstall":       "Mini Panel 제거",
	} {
		ko[k] = v
	}
}
