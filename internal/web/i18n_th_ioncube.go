package web

func init() {
	for k, v := range map[string]string{
		"ioncube.unavailable":  "ไม่รองรับ ionCube",
		"ioncube.selection":    "ยังใช้ PHP โดยไม่มี ionCube ได้ หากแอปต้องการ ให้เลือกเวอร์ชันที่เข้ากันได้",
		"ioncube.current":      "ionCube Loader ไม่พร้อมใช้สำหรับ PHP %s",
		"ioncube.php80":        "ไม่มีตัวโหลด PHP 8.0 ที่เข้ากันได้ในชุดติดตั้ง",
		"ioncube.alpinearm":    "ไม่มีตัวโหลด Alpine ARM64 (musl) ที่เข้ากันได้ในชุดติดตั้ง",
		"ioncube.alpinelegacy": "ไม่มีตัวโหลด Alpine สำหรับ PHP 5.6 หรือ 7.0 ที่เข้ากันได้",
		"ioncube.elarm":        "ตัวโหลด ARM64 รุ่นเก่าไม่เข้ากับ SELinux enforcing บน EL9/10",
		"ioncube.noloader":     "ไม่มีตัวโหลดที่เข้ากันได้หรือไม่ผ่านการตรวจสอบขณะรัน",
	} {
		th[k] = v
	}
}
