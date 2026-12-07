package web

// English text of the page that adds the DNS records of a mail domain to Cloudflare.
func init() {
	for k, v := range map[string]string{
		"page.emailcf":          "เพิ่ม DNS ผ่าน Cloudflare",
		"act.mail.cf":           "เพิ่มเรกคอร์ด DNS ของโดเมนอีเมล %s ไปยัง Cloudflare",
		"mail.cf.btn":           "เพิ่ม DNS ผ่าน Cloudflare",
		"mail.cf.back":          "กลับไปที่อีเมล",
		"mail.cf.title":         "เพิ่มเรกคอร์ด DNS ไปยัง Cloudflare",
		"mail.cf.sub":           "โดเมน %s ใช้เนมเซิร์ฟเวอร์ของ Cloudflare แผงควบคุมสามารถเพิ่มเรกคอร์ดด้านล่างให้คุณได้",
		"mail.cf.recs":          "เรกคอร์ดที่จะเพิ่ม",
		"mail.cf.hostnote":      "หากชื่อโฮสต์อีเมล %s ไม่มีเรกคอร์ด A และเซิร์ฟเวอร์นี้มี IP สาธารณะ ระบบจะเพิ่มเรกคอร์ด A แบบไม่ผ่านพร็อกซีให้ด้วย เรกคอร์ดที่มีอยู่จะยังคงอยู่",
		"mail.cf.token.title":   "อนุญาตให้แผงควบคุมแก้ไข DNS ของโดเมนนี้",
		"mail.cf.step1.a":       "เปิดหน้าสร้าง API token ของ Cloudflare:",
		"mail.cf.step2":         "เลือก Create Token แล้วเลือกเทมเพลต Edit zone DNS",
		"mail.cf.step3":         "ใต้ Zone Resources ให้เลือกโซน %s สิทธิ์ที่จำเป็น: Zone · DNS · Edit และ Zone · Zone · Read",
		"mail.cf.step4":         "สร้างโทเค็นแล้ววางด้านล่าง ลบโทเค็นใน Cloudflare หลังใช้งาน",
		"mail.cf.token":         "API token",
		"mail.cf.token.hint":    "ใช้เฉพาะการดำเนินการนี้และจะไม่ถูกเก็บไว้บนเซิร์ฟเวอร์",
		"mail.cf.add":           "เพิ่มเรกคอร์ด",
		"mail.cf.zone":          "โซน: %s",
		"mail.cf.st.added":      "เพิ่มแล้ว",
		"mail.cf.st.exists":     "มีอยู่แล้ว",
		"mail.cf.st.conflict":   "ขัดแย้งกับเรกคอร์ดที่มีอยู่",
		"mail.cf.st.failed":     "ล้มเหลว",
		"mail.cf.nohostip":      "ไม่พบ IP สาธารณะ จึงไม่ได้เพิ่มเรคคอร์ด A สำหรับ %s โปรดเพิ่มด้วยตนเอง",
		"mail.cf.conflict":      "มีเรคคอร์ดที่ขัดแย้งอยู่ แผงควบคุมจะไม่เขียนทับหรือลบเรคคอร์ดนั้น โปรดตรวจสอบและแก้ไขด้วยตนเองใน Cloudflare",
		"mail.cf.err.token":     "API token ไม่ถูกต้อง ใช้ตัวอักษร ตัวเลข ขีดล่าง หรือขีดกลาง 20–128 ตัว",
		"mail.cf.err.nodomain":  "ยังไม่ได้เพิ่มโดเมนนี้ในเมลเซิร์ฟเวอร์",
		"mail.cf.err.badtoken":  "Cloudflare ปฏิเสธ API token นี้ โปรดตรวจสอบโทเค็น",
		"mail.cf.err.noperm":    "สิทธิ์ของโทเค็นไม่เพียงพอ โปรดให้สิทธิ์ Zone · DNS · Edit และ Zone · Zone · Read สำหรับโซนที่ถูกต้อง",
		"mail.cf.err.nozone":    "โทเค็นไม่สามารถเข้าถึงโซนของโดเมนนี้ได้ โปรดเลือกโซนที่ถูกต้องเมื่อสร้างโทเค็น",
		"mail.cf.err.ratelimit": "ถึงขีดจำกัดอัตราของ Cloudflare แล้ว โปรดลองอีกครั้งในอีกหนึ่งนาที",
		"mail.cf.err.network":   "ไม่สามารถเชื่อมต่อกับ Cloudflare จากเซิร์ฟเวอร์นี้ได้",
		"mail.cf.err.off":       "โปรดเปิดใช้งานเมลเซิร์ฟเวอร์ก่อน",
	} {
		th[k] = v
	}
}
