package web

func init() {
	for k, v := range map[string]string{
		"page.dashboard":        "ภาพรวม",
		"ui.operations":         "การดำเนินงาน",
		"ui.protection":         "การป้องกัน",
		"ui.observability":      "การติดตาม",
		"ui.system":             "ระบบ",
		"ui.keys":               "แป้นพิมพ์ลัด",
		"ui.keys.single":        "เปิดใช้แป้นลัดแบบปุ่มเดียว",
		"ui.search":             "ค้นหาด่วน",
		"ui.search.placeholder": "ค้นหาหน้าหรือเว็บไซต์…",
		"ui.search.empty":       "ไม่พบผลลัพธ์ที่ตรงกัน",
		"ui.close":              "ปิด",
		"ui.open.source":        "แผงควบคุมแบบโอเพนซอร์ส",
		"ui.recent":             "กิจกรรมล่าสุด",
		"ui.server":             "ข้อมูลเซิร์ฟเวอร์",
		"ui.os":                 "ระบบปฏิบัติการ",
		"ui.view.all":           "ดูทั้งหมด",
	} {
		th[k] = v
	}
}
