package web

func init() {
	for k, v := range map[string]string{
		"kind.go":           "Go / ไบนารี Linux",
		"new.desc.go":       "เรียกใช้แอป HTTP ที่คอมไพล์สำหรับ Linux ด้วย Go หรือภาษาอื่นเป็นบริการของเว็บไซต์",
		"new.go.entry":      "พาธของไฟล์ปฏิบัติการในโฟลเดอร์หลักของเว็บไซต์ แอปรับการเชื่อมต่อบน 127.0.0.1 ที่พอร์ตจากตัวแปร PORT",
		"go.run.hint":       "อัปโหลดไฟล์ผ่านตัวจัดการไฟล์ ให้สิทธิ์เรียกใช้แก่บัญชีเว็บไซต์ แล้วนำการตั้งค่าไปใช้เพื่อเริ่มบริการ",
		"page.benix":        "Benix",
		"benix.intro":       "ติดตั้ง Benix %s จาก GitHub โดยใช้โดเมนเดียวกันสำหรับเว็บไซต์และ API",
		"benix.deploy":      "ติดตั้ง Benix",
		"benix.apply":       "นำไปใช้และเริ่มใหม่",
		"benix.empty":       "ยังไม่ได้ตั้งค่าเว็บไซต์ Benix",
		"benix.dns":         "ชี้โดเมนมายังเซิร์ฟเวอร์นี้ แล้วออกใบรับรองในแท็บ SSL ของเว็บไซต์",
		"benix.benchmark":   "ทดสอบประสิทธิภาพ VPS",
		"benix.local":       "วัดประสิทธิภาพ CPU หน่วยความจำ และดิสก์ของ VPS นี้ ผลจะอยู่ในเซสชันนี้ 30 นาทีหากไม่ได้เผยแพร่",
		"benix.running":     "กำลังทดสอบประสิทธิภาพ หน้าจะรีเฟรชอัตโนมัติ",
		"benix.disk":        "ประสิทธิภาพดิสก์",
		"benix.average":     "ค่าเฉลี่ย",
		"benix.round":       "รอบที่ %d",
		"benix.seq.write":   "เขียนแบบลำดับ",
		"benix.seq.read":    "อ่านแบบลำดับ",
		"benix.latency":     "เวลาแฝง",
		"benix.block":       "ขนาดบล็อก",
		"benix.read.iops":   "IOPS การอ่าน",
		"benix.write.iops":  "IOPS การเขียน",
		"benix.read.bw":     "แบนด์วิดท์การอ่าน",
		"benix.write.bw":    "แบนด์วิดท์การเขียน",
		"benix.network":     "ความเร็วเครือข่าย",
		"benix.endpoint":    "เซิร์ฟเวอร์ทดสอบ",
		"benix.download":    "ดาวน์โหลด",
		"benix.upload":      "อัปโหลด",
		"benix.run":         "เริ่มทดสอบ",
		"benix.metric":      "ตัวชี้วัด",
		"benix.value":       "ผลลัพธ์",
		"benix.public":      "ดูรายงานสาธารณะ",
		"benix.publish":     "เผยแพร่ผลลัพธ์",
		"benix.needs.https": "ติดตั้ง Benix และเปิด HTTPS เพื่อเผยแพร่ผลนี้",
		"benix.expired":     "ผลหมดอายุ ถูกแทนที่ หรือกำลังเผยแพร่",
	} {
		th[k] = v
	}
}
