package web

// English text of the terminal.
func init() {
	for k, v := range map[string]string{
		"tab.terminal":              "เทอร์มินัล",
		"term.hint":                 "เข้าสู่ระบบด้วยบัญชีของเว็บไซต์.",
		"term.connecting":           "กำลังเชื่อมต่อ…",
		"term.connected":            "เชื่อมต่อแล้ว",
		"term.closed":               "เซสชันสิ้นสุดแล้ว",
		"term.failed":               "การเชื่อมต่อล้มเหลว",
		"term.off":                  "โปรดเปิดใช้งานการเข้าถึง SSH/SFTP สำหรับเว็บไซต์นี้ก่อนในแท็บ",
		"term.loginfail":            "ไม่สามารถเข้าสู่ระบบด้วยบัญชีของเว็บไซต์ได้ ตรวจสอบคีย์แผงควบคุมในแท็บ SSH/SFTP",
		"term.toomany":              "เปิดเทอร์มินัลมากเกินไป โปรดปิดบางส่วนแล้วลองอีกครั้ง",
		"term.snippets":             "คำสั่งที่บันทึกไว้",
		"term.snippets.add":         "เพิ่มคำสั่งที่บันทึก",
		"term.snippets.insert":      "แทรกในเทอร์มินัล",
		"term.snippets.invalid":     "ป้อนชื่อและคำสั่งหนึ่งบรรทัดที่ไม่มีอักขระควบคุม",
		"term.snippets.unavailable": "ไม่สามารถอ่านหรือบันทึกคำสั่งบนเซิร์ฟเวอร์ได้",
		"site.insights.hint":        "วัดประสิทธิภาพเว็บไซต์ด้วย Google Lighthouse",
		"site.insights.open":        "ทดสอบประสิทธิภาพ",
		"site.insights.mobile":      "มือถือ",
		"site.insights.desktop":     "เดสก์ท็อป",
		"site.insights.score":       "คะแนนประสิทธิภาพ",

		"site.insights.error":       "Google ไม่ส่งรายงานกลับมา",
		"site.insights.quota":       "โควตา PageSpeed หมดแล้ว ใช้คีย์ API ของคุณเองหรือเปิด Google",
		"site.insights.key.error":   "ตรวจสอบคีย์ API และสิทธิ์ใน Google Cloud",
		"site.insights.audit.error": "Lighthouse วัดผลไม่สำเร็จ",
		"site.insights.google":      "เปิด PageSpeed Insights ใน Google",
		"site.insights.key.set":     "บันทึกแล้ว",
		"site.dns.hint":             "เชื่อมต่อโทเค็น API ที่มีสิทธิ์ Zone Read และ DNS Edit สำหรับโซนที่ต้องการจัดการ",
		"site.dns.error":            "คำขอ Cloudflare ล้มเหลว ตรวจสอบโทเค็นและระเบียน",
		"page.cloudflare-dns":       "Cloudflare DNS",
		"site.dns.legacy":           "ใช้การเชื่อมต่อเดิมของเว็บไซต์",
		"site.dns.open":             "เปิดโซน",
		"site.dns.connect":          "เชื่อมต่อ Cloudflare",
		"site.dns.disconnect":       "ยกเลิกการเชื่อมต่อ",
		"site.dns.add":              "เพิ่มระเบียน DNS",
		"site.dns.value":            "ค่า",
		"site.dns.priority":         "ลำดับความสำคัญ",
		"site.dns.confirm":          "ยืนยันการลบ",
		"term.history.notice":       "ผู้ดูแลระบบดูคำสั่ง Bash ได้สูงสุด 72 ชั่วโมง",
		"term.history":              "ประวัติคำสั่ง",
		"term.history.retention":    "คำสั่ง Bash ในช่วง 72 ชั่วโมงล่าสุด เวลาเป็น UTC",
		"term.history.empty":        "ยังไม่มีคำสั่งที่บันทึก",
		"term.history.error":        "อ่านประวัติไม่สำเร็จ",
	} {
		th[k] = v
	}
}
