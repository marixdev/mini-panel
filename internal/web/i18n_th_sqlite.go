package web

func init() {
	for k, v := range map[string]string{
		"page.sqlitebrowse":     "SQLite",
		"sqlite.browser.open":   "ดูข้อมูล",
		"sqlite.browser.note":   "แสดงตัวอย่างแบบอ่านอย่างเดียว: สูงสุด 50 ตาราง 20 คอลัมน์ และ 20 แถว ค่าที่ยาวจะถูกตัดให้สั้นลง",
		"sqlite.browser.tables": "ตาราง",
		"sqlite.browser.error":  "ไม่สามารถเปิดตัวอย่าง SQLite ได้",
		"sqlite.note":           "ฐานข้อมูล SQLite จัดเก็บไว้นอกไดเรกทอรีเว็บสาธารณะและรวมอยู่ในข้อมูลสำรองใหม่ที่ลงนามแล้ว ยังไม่รองรับการแก้ไขผ่านเบราว์เซอร์",
		"sqlite.restore.new":    "ID ฐานข้อมูลใหม่",
		"sqlite.confirm.site":   "ยืนยันชื่อเว็บไซต์",
	} {
		th[k] = v
	}
}
