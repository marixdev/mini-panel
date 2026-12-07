package web

// English text of the "add a website" flow.
func init() {
	for k, v := range map[string]string{
		"page.sitenew":     "웹사이트 추가",
		"sites.new":        "웹사이트 추가",
		"new.title":        "웹사이트 추가",
		"new.sub":          "만들 웹사이트 유형을 선택하세요.",
		"new.back":         "뒤로",
		"new.create":       "웹사이트 만들기",
		"new.desc.php":     "WordPress나 Laravel 같은 PHP 웹사이트입니다. 각 웹사이트에 별도의 PHP 프로세스 풀이 할당됩니다.",
		"new.desc.python":  "Python 애플리케이션(Flask, Django, FastAPI 등)을 전용 가상 환경에서 서비스로 실행하며, nginx가 요청을 전달합니다.",
		"new.desc.node":    "전용 서비스로 실행되는 Node.js 애플리케이션이며, nginx가 요청을 전달합니다.",
		"new.desc.static":  "기존 HTML, CSS, 이미지 파일을 제공합니다.",
		"new.desc.proxy":   "다른 서버의 애플리케이션 등 다른 주소로 모든 요청을 전달합니다.",
		"f.hosts.hint":     "도메인 하나를 입력하세요. 예: example.com. www는 나중에 개요에서 설정하고, 인증서는 SSL 탭에서 발급하세요.",
		"f.user":           "웹사이트 계정",
		"f.user.hint":      "이 웹사이트의 기본 SSH/SFTP 계정입니다. 도메인에서 자동으로 채워지며 변경할 수 있습니다.",
		"f.password":       "계정 비밀번호",
		"f.password.hint":  "SSH/SFTP에 사용됩니다. 생성 후 결과 페이지에 한 번만 표시되므로 반드시 저장하세요.",
		"f.password.gen":   "새 비밀번호 생성",
		"f.password.empty": "비워 두면 자동으로 생성됩니다",
		"res.access":       "SSH/SFTP 로그인\n  서버:     %s\n  사용자 이름: %s\n  비밀번호:   %s",
		"err.password":     "비밀번호가 올바르지 않습니다. 공백, 따옴표, 백슬래시, 백틱 없이 12~64자로 입력하세요.",
		"err.sitename":     "도메인에서 웹사이트 이름을 만들 수 없습니다. 도메인을 확인하세요.",
		"err.kind":         "웹사이트 유형이 올바르지 않습니다.",
		"err.nohosts":      "도메인을 하나 이상 입력하세요.",
		"err.userreserved": "계정 이름 %q은(는) 시스템에서 예약되어 있습니다. 다른 이름을 선택하세요.",
		"err.userexists":   "계정 %q이(가) 이 서버에 이미 있습니다. 다른 이름을 선택하세요.",
		"err.userused":     "계정 %q은(는) 이미 웹사이트 %q에서 사용 중입니다. 다른 이름을 선택하세요.",
		"err.siteused":     "이름이 %q인 웹사이트가 이미 있습니다.",
		"err.phpmissing":   "PHP %q이(가) 설치되어 있지 않습니다. 다음 명령으로 설치하세요: mpn plan -php <version> -apply",
		"err.nodemissing":  "Node.js %q이(가) 설치되어 있지 않습니다. 다음 명령으로 설치하세요: mpn plan -node <version> -apply",
		"new.nophp":        "설치된 PHP 버전이 없습니다. 다음 명령으로 설치하세요: mpn plan -php 8.4 -apply",
		"new.nonode":       "설치된 Node.js 버전이 없습니다. 다음 명령으로 설치하세요: mpn plan -node 22 -apply",
		"err.exitstatus":   "명령이 실패했습니다. 아래 결과 상세를 확인하세요.",
	} {
		ko[k] = v
	}
}
