package web

// English text of the terminal.
func init() {
	for k, v := range map[string]string{
		"tab.terminal":    "เทอร์มินัล",
		"term.hint":       "เข้าสู่ระบบด้วยบัญชีของเว็บไซต์ แผงควบคุมไม่เก็บสิ่งที่คุณพิมพ์หรือเห็นที่นี่",
		"term.connecting": "กำลังเชื่อมต่อ…",
		"term.connected":  "เชื่อมต่อแล้ว",
		"term.closed":     "เซสชันสิ้นสุดแล้ว",
		"term.failed":     "การเชื่อมต่อล้มเหลว",
		"term.off":        "โปรดเปิดใช้งานการเข้าถึง SSH/SFTP สำหรับเว็บไซต์นี้ก่อนในแท็บ",
		"term.loginfail":  "ไม่สามารถเข้าสู่ระบบด้วยบัญชีของเว็บไซต์ได้ ตรวจสอบคีย์แผงควบคุมในแท็บ SSH/SFTP",
		"term.toomany":    "เปิดเทอร์มินัลมากเกินไป โปรดปิดบางส่วนแล้วลองอีกครั้ง",
	} {
		th[k] = v
	}
}
