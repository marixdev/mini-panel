package web

// English text of the shell of every page: the name, the navigation, the sign-in form and the errors of the first-run page.
func init() {
	for k, v := range map[string]string{
		"app.name":         "Mini Panel",
		"theme.toggle":     "สลับธีมสว่าง/มืด",
		"nav.main":         "การนำทางหลัก",
		"nav.skip":         "ข้ามไปยังเนื้อหา",
		"login.title":      "เข้าสู่ระบบ",
		"login.wrong":      "ชื่อผู้ใช้หรือรหัสผ่านไม่ถูกต้อง",
		"login.locked":     "ลองผิดหลายครั้งเกินไป โปรดลองอีกครั้งใน %d วินาที",
		"page.login":       "เข้าสู่ระบบ",
		"page.setup":       "ตั้งค่า Mini Panel",
		"page.notfound":    "ไม่พบหน้า",
		"setup.err.user":   "ชื่อผู้ใช้ไม่ถูกต้อง ใช้ตัวอักษรพิมพ์เล็ก ตัวเลข ยัติภังค์ หรือขีดล่าง โดยขึ้นต้นด้วยตัวอักษร",
		"setup.err.short":  "รหัสผ่านต้องมีอย่างน้อย %d ตัวอักษร",
		"setup.err.long":   "รหัสผ่านยาวเกินไป (สูงสุด 256 ตัวอักษร)",
		"setup.err.match":  "รหัสผ่านไม่ตรงกัน",
		"setup.err.hash":   "ไม่สามารถแฮชรหัสผ่านได้ โปรดลองอีกครั้ง",
		"setup.err.nosave": "ไม่สามารถบันทึกบัญชีได้ เนื่องจากยังไม่ได้กำหนดค่าที่เก็บข้อมูลบัญชี",
		"setup.err.write":  "ไม่สามารถบันทึกบัญชีได้: %s",
	} {
		th[k] = v
	}
}
