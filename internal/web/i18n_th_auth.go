package web

// English text of the sign-in, first-run and not-found pages.
func init() {
	for k, v := range map[string]string{
		"notfound.description":     "ไม่มีที่อยู่นี้อยู่หรือมีการเปลี่ยนแปลง ตรวจสอบ URL หรือกลับไปที่หน้าแรก",
		"setup.description":        "นี่คือบัญชีเดียวที่ใช้เข้าสู่ระบบ Mini Panel เลือกชื่อผู้ใช้และรหัสผ่านของคุณ",
		"setup.password.hint":      "อย่างน้อย 12 ตัวอักษร คุณสามารถใช้วลีรหัสผ่านได้",
		"login.code.hint":          "กรอกรหัส 6 หลักจากแอปยืนยันตัวตนของคุณ",
		"login.description":        "ใช้บัญชีผู้ดูแลระบบของคุณเพื่อดำเนินการต่อ",
		"notfound.document.title":  "ไม่พบหน้า - Mini Panel",
		"setup.username.hint":      "ใช้ได้เฉพาะตัวพิมพ์เล็ก ตัวเลข และเครื่องหมายขีดกลาง",
		"setup.submit":             "สร้างบัญชีและเข้าสู่ระบบ",
		"notfound.heading":         "ไม่พบหน้านี้",
		"login.document.title":     "เข้าสู่ระบบ - Mini Panel",
		"setup.heading":            "สร้างบัญชีของคุณ",
		"foot.cpu":                 "%s CPU",
		"foot.ram":                 "%s RAM",
		"login.heading":            "เข้าสู่ระบบแผงควบคุมของคุณ",
		"setup.document.title":     "ตั้งค่า Mini Panel",
		"notfound.back":            "ย้อนกลับ",
		"setup.badge":              "การตั้งค่าเริ่มต้น",
		"login.code.heading":       "กรอกรหัสยืนยันของคุณ",
		"setup.password.confirm":   "ยืนยันรหัสผ่าน",
		"setup.locked":             "เปิดหน้านี้ด้วยลิงก์ตั้งค่าที่แสดงไว้ท้ายการติดตั้ง หากคุณไม่มีลิงก์แล้ว ให้เข้าสู่ระบบเซิร์ฟเวอร์ผ่าน SSH แล้วรันคำสั่ง:",
		"setup.locked.hint":        "ลิงก์นี้ใช้งานได้จนกว่าจะสร้างบัญชีแรกเท่านั้น",
		"notfound.home":            "ไปที่หน้าแรก",
		"auth.username":            "ชื่อผู้ใช้",
		"auth.password.show.label": "แสดงรหัสผ่าน",
		"auth.skip":                "ข้ามไปที่แบบฟอร์ม",
		"auth.code":                "รหัสยืนยัน",
		"auth.signin":              "เข้าสู่ระบบ",
		"auth.confirm":             "ยืนยัน",
		"auth.password":            "รหัสผ่าน",
		"auth.password.show":       "แสดง",
		"auth.password.hide":       "ซ่อน",
		"language.label":           "ภาษา",
	} {
		th[k] = v
	}
}
