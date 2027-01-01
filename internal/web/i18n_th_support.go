package web

func init() {
	for k, v := range map[string]string{
		"page.support":        "ศูนย์ช่วยเหลือ",
		"support.activate":    "เปิดใช้งาน Mini Panel เพื่อใช้บริการช่วยเหลือ",
		"support.unavailable": "บริการช่วยเหลือไม่พร้อมใช้งานชั่วคราว โปรดลองอีกครั้ง",
		"support.staff":       "ทีมช่วยเหลือ",
		"support.you":         "คุณ",
		"support.reply":       "ตอบกลับ",
		"support.privacy":     "อย่าใส่รหัสผ่าน คีย์ส่วนตัว หรือข้อมูลเว็บไซต์ที่ละเอียดอ่อน",
		"support.send":        "ส่ง",
		"support.new":         "คำขอใหม่",
		"support.subject":     "หัวข้อ",
		"support.message":     "อธิบายปัญหา",
		"support.tickets":     "คำขอของฉัน",
		"support.empty":       "ยังไม่มีคำขอ",
	} {
		th[k] = v
	}
}
