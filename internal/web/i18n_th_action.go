package web

func init() {
	for k, v := range map[string]string{
		"action.group.site_extensions": "เปลี่ยนส่วนขยาย PHP",
		"page.action2fa":               "ยืนยันการดำเนินการ",
		"action.title":                 "การป้องกันการดำเนินการ",
		"action.scope":                 "ขอบเขตการป้องกัน",
		"action.login":                 "เฉพาะเข้าสู่ระบบ",
		"action.advanced":              "เข้าสู่ระบบและการดำเนินการที่เลือก",
		"action.choose":                "การดำเนินการที่ได้รับการป้องกัน",
		"action.scopehint":             "เลือกการดำเนินการที่ต้องใช้รหัสใหม่ สิทธิ์เดิมยังคงมีผล",
		"action.fresh":                 "ใช้รหัสใหม่ รหัสที่ใช้แล้วไม่สามารถใช้ซ้ำได้",
		"action.save":                  "บันทึกการป้องกัน",
		"action.saved":                 "บันทึกการป้องกันแล้ว",
		"action.invalid":               "เลือกขอบเขตที่ถูกต้องและอย่างน้อยหนึ่งการดำเนินการ",
		"action.expired":               "การยืนยันหมดอายุหรือไม่ถูกต้อง โปรดเริ่มใหม่",
		"action.locked":                "ลองหลายครั้งเกินไปหรือมีรายการรอมากเกินไป โปรดลองใหม่ภายหลัง",
		"action.wrong":                 "รหัสไม่ถูกต้องหรือใช้แล้ว โปรดรอรหัสถัดไป",
		"action.confirmhint":           "ตรวจสอบการดำเนินการก่อนป้อนรหัส การยืนยันหมดอายุในสองนาที",
		"action.confirm":               "ยืนยันและดำเนินการต่อ",
		"action.group.site_create":     "สร้างเว็บไซต์",
		"action.group.site_delete":     "ลบเว็บไซต์",
		"action.group.site_kind":       "เปลี่ยนประเภทเว็บไซต์",
		"action.group.db_delete":       "ลบฐานข้อมูล",
		"action.group.db_password":     "เปลี่ยนรหัสผ่านฐานข้อมูล",
		"action.group.backup_restore":  "กู้คืนข้อมูลสำรอง",
		"action.group.vhost":           "แก้ไขการตั้งค่า Nginx",
		"action.group.terminal":        "เปิดเทอร์มินัล",
		"action.group.ssh":             "จัดการการเข้าถึง SSH/SFTP",
		"action.group.users":           "จัดการบัญชีและสิทธิ์",
		"action.group.password":        "เปลี่ยนรหัสผ่านบัญชี",
		"action.group.security":        "เปลี่ยนการตั้งค่าความปลอดภัย",
		"action.group.services":        "จัดการบริการ",
		"action.group.update":          "อัปเดต Mini Panel",
		"action.group.uninstall":       "ถอนการติดตั้ง Mini Panel",
	} {
		th[k] = v
	}
}
