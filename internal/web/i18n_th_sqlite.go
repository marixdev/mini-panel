package web

func init() {
	for k, v := range map[string]string{
		"sqlite.note":         "ฐานข้อมูล SQLite จัดเก็บไว้นอกไดเรกทอรีเว็บสาธารณะและรวมอยู่ในข้อมูลสำรองใหม่ที่ลงนามแล้ว ยังไม่รองรับการแก้ไขผ่านเบราว์เซอร์",
		"sqlite.restore.new":  "ID ฐานข้อมูลใหม่",
		"sqlite.confirm.site": "ยืนยันชื่อเว็บไซต์",
	} {
		th[k] = v
	}
}
