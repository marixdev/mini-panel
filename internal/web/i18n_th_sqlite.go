package web

func init() {
	for k, v := range map[string]string{
		"page.sqlitebrowse":       "SQLite",
		"sqlite.browser.open":     "จัดการ",
		"sqlite.browser.note":     "เลือกเซลล์ที่มีลิงก์เพื่อแก้ไข แสดงตัวอย่างสูงสุด 50 ตาราง 20 คอลัมน์ และ 20 แถว ค่ายาวจะถูกย่อ",
		"sqlite.browser.tables":   "ตาราง",
		"sqlite.browser.error":    "ไม่สามารถเปิดตัวอย่าง SQLite ได้",
		"sqlite.note":             "ฐานข้อมูล SQLite เป็นส่วนตัวและรวมอยู่ในการสำรองข้อมูลแบบลงนามใหม่",
		"sqlite.restore.new":      "ID ฐานข้อมูลใหม่",
		"sqlite.confirm.site":     "ยืนยันชื่อเว็บไซต์",
		"sqlite.path":             "พาธฐานข้อมูล",
		"sqlite.path.copy":        "คัดลอกพาธ",
		"sqlite.unavailable":      "ติดตั้ง SQLite ในบริการก่อน",
		"sqlite.remove.warn":      "ลบถาวร หยุดแอป ปิดการเชื่อมต่อ และสำรองข้อมูลก่อน หากมีไฟล์ journal หรือ WAL จะไม่สามารถลบได้",
		"sqlite.edit":             "บันทึกการเปลี่ยนแปลง",
		"sqlite.value":            "ค่า",
		"sqlite.edit.unsupported": "แก้ไขเซลล์นี้ไม่ได้ (ข้อมูลไบนารี คอลัมน์ที่สร้างอัตโนมัติ หรือเกิน 4096 ไบต์)",
		"sqlite.edit.error":       "บันทึกไม่ได้ โหลดหน้าใหม่แล้วลองอีกครั้ง",
	} {
		th[k] = v
	}
}
