package web

func init() {
	for k, v := range map[string]string{
		"page.sqlitebrowse":       "SQLite",
		"sqlite.browser.open":     "관리",
		"sqlite.browser.note":     "링크가 있는 셀을 선택하여 수정하세요. 미리보기는 최대 50개 테이블, 20개 열, 20개 행이며 긴 값은 축약됩니다.",
		"sqlite.browser.tables":   "테이블",
		"sqlite.browser.error":    "SQLite 미리보기를 열 수 없습니다.",
		"sqlite.note":             "SQLite 데이터베이스는 비공개이며 새 서명 백업에 포함됩니다.",
		"sqlite.restore.new":      "새 데이터베이스 ID",
		"sqlite.confirm.site":     "웹사이트 이름 확인",
		"sqlite.path":             "데이터베이스 경로",
		"sqlite.path.copy":        "경로 복사",
		"sqlite.unavailable":      "서비스에서 SQLite를 먼저 설치하세요.",
		"sqlite.remove.warn":      "영구 삭제합니다. 앱을 중지하고 연결을 닫은 뒤 백업하세요. journal 또는 WAL 파일이 있으면 삭제할 수 없습니다.",
		"sqlite.edit":             "변경 저장",
		"sqlite.value":            "값",
		"sqlite.edit.unsupported": "이 셀은 편집할 수 없습니다(바이너리, 생성 열 또는 4096바이트 초과).",
		"sqlite.edit.error":       "저장하지 못했습니다. 새로고침하고 다시 시도하세요.",
	} {
		ko[k] = v
	}
}
