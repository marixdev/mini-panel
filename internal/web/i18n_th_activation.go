package web

func init() {
	for k, v := range map[string]string{
		"page.activation":         "เปิดใช้งาน Mini Panel",
		"activation.description":  "เชื่อมโยง VPS นี้กับบัญชี Mini Panel Community",
		"activation.active":       "เปิดใช้งานแล้ว",
		"activation.servers":      "เซิร์ฟเวอร์ของฉัน",
		"activation.instructions": "คัดลอกรหัส ยืนยันในบัญชี Community แล้วตรวจสอบการเปิดใช้งาน",
		"activation.link":         "เปิดหน้าเปิดใช้งาน Community",
		"activation.poll":         "ตรวจสอบการเปิดใช้งาน",
		"activation.privacy":      "ใช้เฉพาะระบบปฏิบัติการและตัวระบุ IP เซิร์ฟเวอร์ที่ได้รับการปกป้อง ไม่ส่งรหัสผ่านในเครื่องหรือข้อมูลเว็บไซต์",
		"activation.begin":        "เริ่มเปิดใช้งานฟรี",
		"activation.unavailable":  "ไม่สามารถเปิดใช้งานได้ชั่วคราว โปรดลองอีกครั้ง",
		"activation.expired":      "รหัสเปิดใช้งานหมดอายุแล้ว โปรดเริ่มใหม่",
	} {
		th[k] = v
	}
}
