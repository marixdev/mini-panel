package web

// English text of the service ports card on the firewall page.
func init() {
	for k, v := range map[string]string{
		"port.title":           "서비스 포트",
		"port.sub":             "SSH, 패널, phpMyAdmin 또는 웹메일을 다른 포트로 옮깁니다. 방화벽과 fail2ban도 변경 사항에 맞춰 조정됩니다.",
		"port.col.svc":         "서비스",
		"port.col.now":         "현재 포트",
		"port.col.new":         "새 포트",
		"port.svc.ssh":         "SSH",
		"port.svc.panel":       "패널",
		"port.svc.pma":         "phpMyAdmin",
		"port.svc.webmail":     "웹메일",
		"port.none":            "설치되지 않음",
		"port.pma.none":        "먼저 서비스 페이지에서 phpMyAdmin을 설치하세요.",
		"port.webmail.none":    "패널을 설치하면 사용할 수 있습니다.",
		"port.webmail.off":     "(웹메일을 켜면 사용됨)",
		"port.busy":            "먼저 위의 변경을 완료하세요.",
		"port.change":          "변경",
		"port.cancel":          "취소하고 기존 포트 유지",
		"port.open":            "%d 포트에서 패널 열기",
		"port.wait.ssh":        "이제 SSH가 %[2]s뿐 아니라 %[1]s에서도 수신 대기합니다.",
		"port.wait.ssh.d":      "%s 포트로 새 SSH 세션을 여세요. 정상 작동하면 기존 포트를 닫으세요. 이미 열려 있는 세션은 유지됩니다. 아무 작업도 하지 않으면 10분 후 기존 포트만 복원됩니다.",
		"port.finish.ssh":      "정상 작동합니다. %s 닫기",
		"port.wait.panel":      "이제 패널이 %[2]d뿐 아니라 %[1]d 포트에서도 응답합니다.",
		"port.wait.panel.go":   "새 포트에서 패널을 열고 그곳에서 변경을 완료하세요. 자체 서명 인증서인 경우 브라우저가 인증서에 대해 다시 한 번 경고합니다. 아무 작업도 하지 않으면 10분 후 기존 포트만 복원됩니다.",
		"port.wait.panel.here": "새 포트로 이 페이지를 열었으므로 정상 작동합니다. 기존 포트를 닫아 완료하세요.",
		"port.finish.panel":    "%d 포트 닫기",
		"port.hint.two":        "SSH와 패널은 두 단계로 변경됩니다. 새 포트가 기존 포트와 함께 열리며, 새 포트가 작동하는지 확인한 후에만 기존 포트가 닫힙니다.",
		"port.hint.provider":   "공급자에 자체 방화벽(보안 그룹)이 있다면 먼저 그곳에서 새 포트를 여세요. 패널은 이를 변경할 수 없습니다.",
		"port.hint.detect":     "SSH 포트는 sshd에서 감지되며, 공급자가 22가 아닌 포트를 설정한 경우에도 마찬가지입니다. 터미널과 파일 관리자는 항상 감지된 포트를 사용합니다.",
		"port.fail":            "포트가 변경되지 않았습니다",
		"port.err.bad":         "잘못된 포트입니다: %s.",
		"port.err.svc":         "알 수 없는 서비스입니다.",
		"port.err.waiting":     "다른 포트 변경이 아직 완료되지 않았습니다. 먼저 완료하거나 취소하세요.",
		"act.port.set":         "%s의 포트를 %d(으)로 변경",
		"act.port.finish":      "%s의 포트 변경 완료",
		"act.port.cancel":      "%s의 포트 변경 취소",
	} {
		ko[k] = v
	}
}
