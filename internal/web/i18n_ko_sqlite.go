package web

func init() {
	for k, v := range map[string]string{
		"page.sqlitebrowse":     "SQLite",
		"sqlite.browser.open":   "데이터 보기",
		"sqlite.browser.note":   "읽기 전용 미리보기: 최대 50개 테이블, 20개 열, 20개 행. 긴 값은 줄여 표시합니다.",
		"sqlite.browser.tables": "테이블",
		"sqlite.browser.error":  "SQLite 미리보기를 열 수 없습니다.",
		"sqlite.note":           "SQLite 데이터베이스는 공개 문서 루트 외부에 저장되며 새로 서명된 백업에 포함됩니다. 브라우저 편집은 아직 지원되지 않습니다.",
		"sqlite.restore.new":    "새 데이터베이스 ID",
		"sqlite.confirm.site":   "웹사이트 이름 확인",
	} {
		ko[k] = v
	}
}
