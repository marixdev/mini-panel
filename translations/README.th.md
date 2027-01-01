<p align="center"><img src="../logo.svg" alt="Mini Panel" width="72"></p>

<h1 align="center">Mini Panel</h1>

<p align="center">
แผงควบคุมโฮสติ้งน้ำหนักเบาสำหรับ VPS ขนาดเล็ก เขียนด้วยภาษา Go ไฟล์ไบนารีเดียว ทำงานได้ดีบนเครื่อง 1 vCPU / RAM 256 MiB<br>
<a href="https://mpanel.biz">mpanel.biz</a> · <a href="https://mpanel.biz/install/">ติดตั้ง</a> · <a href="https://github.com/marixdev/mini-panel/releases">รุ่นที่เผยแพร่</a> · <a href="https://demo.mpanel.biz">เดโม</a> · <a href="https://t.me/minipanelbiz">Telegram</a>
</p>

<p align="center"><a href="../README.md">English</a> · <a href="README.vi.md">Tiếng Việt</a> · <a href="README.zh.md">简体中文</a> · <a href="README.ja.md">日本語</a> · <a href="README.ko.md">한국어</a> · <a href="README.de.md">Deutsch</a> · <a href="README.fr.md">Français</a> · <a href="README.es.md">Español</a> · <a href="README.pt.md">Português (Brasil)</a> · <a href="README.id.md">Bahasa Indonesia</a> · <a href="README.ru.md">Русский</a> · <a href="README.tr.md">Türkçe</a> · <b>ไทย</b> · <a href="README.fil.md">Filipino</a></p>

---

## ติดตั้ง

เข้าสู่ระบบ VPS ด้วยผู้ใช้ root แล้วรันคำสั่ง:

```sh
curl -fsSL https://mpanel.biz/install.sh | sh
```

ตัวติดตั้งตรวจสอบลายเซ็น minisign ของ SHA256SUMS และ checksum โปรแกรม PHP, Node.js และฐานข้อมูลเป็นตัวเลือก

Nginx 1.30.9 ทุกตระกูล PageSpeed บน Debian/Ubuntu, EL และ Alpine amd64/arm64 ในโปรไฟล์หน่วยความจำเต็ม (ตั้งแต่ 512 MiB ตามสเปก); ModSecurity เป็นตัวเลือก คง SELinux enforcing

เมื่อติดตั้งเสร็จ ให้เปิดลิงก์ตั้งค่าที่ตัวติดตั้งแสดง (`https://<IP>:2610/setup?t=…`) เพื่อสร้างบัญชีผู้ดูแลระบบ ลิงก์นี้มีคีย์ใช้ครั้งเดียว และใช้ได้จนกว่าจะมีบัญชี หากต้องการดูลิงก์อีกครั้ง ใช้คำสั่ง `mpn web setup-link`

ตัวเลือก: `MPN_VERSION=1.0.2` ติดตั้งเวอร์ชันที่กำหนดไว้แน่นอน, `MPN_PANEL_PORT=2610` เปลี่ยนพอร์ตของแผงควบคุม

**ระบบปฏิบัติการ:** Ubuntu 22.04, 24.04, 26.04, Debian 12, 13 และ AlmaLinux, Rocky Linux, CentOS Stream 9, 10 บนสถาปัตยกรรม x86_64 หรือ arm64 (aarch64) ในกลุ่ม RHEL จะเปิด SELinux ไว้ และปิด firewalld (แผงควบคุมจัดการไฟร์วอลล์ด้วย nftables)


## การรองรับและข้อจำกัดของ 1.5.0

- RAM ขั้นต่ำ 256 MiB แนะนำ 512 MiB ที่ 256 MiB รองรับเว็บสแตติก reverse proxy PHP และ SQLite CLI ไม่แสดงการจัดการฐานข้อมูล บริการหนัก และแอปเบื้องหลัง 128 MiB ไม่รองรับอย่างเป็นทางการ
- Alpine Linux 3.25 (amd64/arm64) ใช้ OpenRC และแพ็กเกจ musl โดยกำเนิด HTTPS ของแผงคงที่พอร์ต 2610 การเผยแพร่เว็บ (80/443) เปิดตามค่าเริ่มต้น SSH/SFTP แยกต่างหาก ไม่มี MySQL บน Alpine; MariaDB, PostgreSQL และ Valkey (โปรโตคอล Redis) มีในโปรไฟล์เต็ม
- แก้ไขการตรวจจับ RAM บน systemd เพื่อไม่ให้ขีดจำกัดของแต่ละโปรเซสซ่อนฟีเจอร์โดยผิดพลาด
- Nginx 1.30.9 ทุกตระกูล PageSpeed บน Debian/Ubuntu, EL และ Alpine amd64/arm64 ในโปรไฟล์หน่วยความจำเต็ม (ตั้งแต่ 512 MiB ตามสเปก); ModSecurity เป็นตัวเลือก คง SELinux enforcing
- PHP 5.6, 7.0–7.4, 8.0–8.5 และ Node.js 18/20/22/24/26 รุ่นเก่าสำหรับความเข้ากันได้เท่านั้น ภาพรวมเว็บไซต์ → ส่วนขยาย PHP เปิดปิดต่อเว็บไซต์ได้ เตรียม ionCube เมื่อเข้ากันได้และปิดไว้จนกว่าจะเปิด โมดูลในตัวหรือไม่รองรับสลับไม่ได้
- SQLite เป็นตัวเลือกไม่ต้องมี daemon ติดตั้งใน Services; โปรไฟล์เต็มจัดการสร้าง ลบ และไฟล์ส่วนตัวนอก web root ในเว็บไซต์ → ฐานข้อมูล แก้ไขแถว/ตาราง นำเข้า/ส่งออก JSON, CSV และ SQL INSERT ค่าคงที่ (100 แถว / 64 KiB ต่อการนำเข้า ส่งออกเป็นหน้า) ไม่รัน SQL ใด ๆ หรือกู้ dump ทั้งหมด ใช้สำรองข้อมูลที่เซ็นไว้สำหรับการกู้คืนเต็ม
- การตั้งค่าบัญชี: TOTP เฉพาะล็อกอินหรือการกระทำสำคัญที่เลือก แก้ไขภายหลังได้ สิทธิ์ที่มอบหมายไม่คงอยู่เมื่อสร้างเว็บใหม่ การตั้งค่า nginx แบบดิบสำหรับแอดมินส่วนกลางเท่านั้น ตั๋ว DB browser จำกัดขอบเขตและหมดอายุ
- สำรองข้อมูลรวม snapshot SQLite ที่สอดคล้องกับ WAL การกู้คืนไม่เขียนทับ ID เดิม DNS Agent บน Alpine เป็นบริการ OpenRC แยกต่างหาก DNS authoritative ต้องใช้ TCP และ UDP 53

- Alpine 3.25: หากไม่มี curl ให้รัน `apk add curl` เว็บไซต์เปิดสาธารณะผ่าน IPv4 และ IPv6 (80/443) ตามค่าเริ่มต้น โปรดอนุญาตพอร์ตในไฟร์วอลล์ผู้ให้บริการ พอร์ตแผงควบคุมคงที่ 2610 สำรองข้อมูลก่อนอัปเดต การย้อนกลับไบนารีไม่ใช่การกู้ข้อมูลทั้งหมด Alpine รองรับการถอนการติดตั้ง Mini Panel จากหน้าอัปเดตหรือคำสั่ง `mpn uninstall` พร้อมตัวเลือกสำรองเว็บไซต์ก่อนถอนการติดตั้ง โปรดส่งออกอีเมลและ DNS แยกต่างหากก่อนถอนการติดตั้ง
- บริการเบื้องหลัง systemd, vHost ดิบ และคำแนะนำ log systemd ใช้กับ Debian/Ubuntu และ EL ไม่ใช่ Alpine ให้ใช้ log เว็บไซต์ที่มีอยู่บน Alpine เฉพาะผู้ดูแลระบบส่วนกลางแก้ไข vHost ดิบได้
- โปรไฟล์เต็มของ Alpine (512 MiB ขึ้นไปตามค่าที่ระบุ) รองรับตัวจัดการ WordPress และแอป PHP แบบคลิกเดียวบน Nginx หรือ Apache hybrid ด้วย PHP native หรือที่คอมไพล์จากซอร์สตามรุ่นขั้นต่ำ (WordPress ≥7.4; Laravel/Yii ≥8.2; CodeIgniter/CakePHP ≥8.1; phpBB ≥7.2) PHP 8.1/8.2 ใช้โมดูล intl ที่ตรวจสอบแล้วเมื่อจำเป็น แนะนำ 1 GiB สำหรับ Composer PHP เก่าใช้เพื่อความเข้ากันได้เท่านั้น ไม่ข้ามการตรวจสอบความปลอดภัย เปิด SSH/SFTP แยกตามเว็บไซต์

[ionCube](https://github.com/marixdev/mini-panel/blob/main/docs/ioncube-compatibility.md)


## คุณสมบัติ

- **เว็บไซต์:** PHP 5.6 และ 7.0 ถึง 8.5 (แต่ละไซต์มี PHP-FPM pool ของตัวเอง), Node.js 18 ถึง 24, Python, เว็บไซต์แบบ static และ reverse proxy แต่ละไซต์มีบัญชีระบบของตัวเอง โดเมน SSH/SFTP ตัวจัดการไฟล์ terminal บนเว็บ cron บันทึก (log) และ vHost ที่แก้ไขได้ (ตรวจด้วย `nginx -t` ก่อนโหลด)
- **ตัวติดตั้งแอป:** WordPress, Laravel, CodeIgniter 4, CakePHP, Yii 2 พร้อมหน้าจัดการ WordPress (อัปเดต ปลั๊กอิน ธีม)
- **SSL:** Let's Encrypt พร้อมตรวจสอบ DNS ก่อนและต่ออายุอัตโนมัติ ใบรับรองแบบกำหนดเอง และการสร้าง CSR แผงควบคุมมีใบรับรองของตัวเองด้วย
- **ฐานข้อมูล:** MariaDB หรือ MySQL ผู้ใช้หนึ่งคนต่อหนึ่งฐานข้อมูล phpMyAdmin ที่ลงชื่อเข้าใช้ด้วยบัญชีชั่วคราว
- **อีเมล** (ปิดเป็นค่าเริ่มต้น): Postfix, Dovecot, OpenDKIM จัดการโดเมน กล่องจดหมาย และนามแฝงภายในแต่ละเว็บไซต์ พร้อมระเบียน MX/SPF/DKIM/DMARC ที่เพิ่มเข้า Cloudflare ได้ทันที เว็บเมล [mpn-mail](https://github.com/marixdev/mpn-mail) จะปิดตัวเองเมื่อไม่มีใครใช้งาน

  เปิด **Website → Email** ฟอร์มสร้างกล่องจดหมายจะเติมรหัสผ่านสุ่มให้ไว้ก่อน และคุณเปลี่ยนได้ หากต้องการสร้างกล่องจดหมายครั้งละสูงสุด 50 กล่อง ให้อัปโหลดไฟล์ CSV ที่เป็น UTF-8, ไฟล์ Excel `.xlsx` หรือไฟล์ TXT ที่เป็น UTF-8 (ขนาดไม่เกิน 256 KiB) ไฟล์ CSV และชีตแรกของ Excel ใช้คอลัมน์ `address,password,quota_mb` ตามลำดับนี้ ไฟล์ TXT มีหนึ่งที่อยู่ต่อหนึ่งบรรทัด ใช้ที่อยู่เต็มของโดเมนอีเมลของเว็บไซต์ หรือชื่อท้องถิ่นเช่น `support` เว้นช่องรหัสผ่านว่างไว้เพื่อให้ระบบสร้างให้ คัดลอกรหัสผ่านที่สร้างจากผลลัพธ์ก่อนออกจากหน้านี้
- **สำรองข้อมูล:** ทุกคืน เก็บ 7 ชุด กู้คืนจากหน้าเว็บได้ คัดลอกออกนอกเซิร์ฟเวอร์ผ่าน rclone ไปยัง Google Drive, S3 (Cloudflare R2, AWS, Wasabi), Backblaze B2, SFTP, WebDAV หรือ FTP MANIFEST ของแต่ละชุดจะถูกลงลายมือชื่อด้วยคีย์ของเครื่องนั้นเอง
- **ความปลอดภัย:** ไฟร์วอลล์ nftables ที่ไม่สามารถล็อก SSH หรือพอร์ตของแผงควบคุมได้, ModSecurity พร้อม OWASP CRS, fail2ban, การยืนยันตัวตนสองขั้นตอน (TOTP) และแสดงที่อยู่จริงของผู้เข้าชมเมื่อไซต์อยู่หลัง Cloudflare
- **การตรวจสอบระบบ:** CPU, หน่วยความจำ, load, เครือข่าย, ดิสก์ และสถานะบริการ ย้อนหลัง 24 ชั่วโมง
- **อัปเดต:** จาก **Update** ในเมนูหลัก หรือรัน `mpn update -apply` รุ่นใหม่จะถูกติดตั้งก็ต่อเมื่อลายเซ็นตรงกับกุญแจที่ฝังอยู่ในโปรแกรม
- **อินเทอร์เฟซ** รองรับ 14 ภาษา (อังกฤษ เวียดนาม จีนตัวย่อ ญี่ปุ่น เกาหลี เยอรมัน ฝรั่งเศส สเปน โปรตุเกส (บราซิล) อินโดนีเซีย รัสเซีย ตุรกี ไทย และฟิลิปปินส์) มีทั้งธีมสว่างและธีมมืด

## การทำงาน

- `mpn web` ให้บริการอินเทอร์เฟซโดยใช้ผู้ใช้ที่ไม่มีสิทธิ์ root รับการเชื่อมต่อบน Unix socket `/run/mpn-web/web.sock` ซึ่ง systemd เป็นผู้เปิดค้างไว้ เฉพาะ nginx และ phpMyAdmin เท่านั้นที่เปิดได้ และอยู่หลัง nginx ที่ใช้ TLS
- แอป Node.js และ Python รับการเชื่อมต่อบน Unix socket ของตัวเอง (`/run/mpn-app/<site>/app.sock` มีพาธอยู่ใน `SOCKET` และ `PORT`) ที่มีเพียง nginx เท่านั้นที่เข้าถึงได้ ในกลุ่ม RHEL แอปจะรับการเชื่อมต่อที่พอร์ตของ `127.0.0.1`
- `mpn root` คือตัวช่วยที่ทำงานด้วยสิทธิ์ root รับการเชื่อมต่อบน Unix socket และรับเฉพาะรายการคำสั่งที่กำหนดไว้ตายตัว ทุกค่าจะถูกตรวจซ้ำก่อนกลายเป็นอาร์กิวเมนต์ของคำสั่ง และไม่มีการใช้ shell
- รหัสผ่าน กุญแจส่วนตัว และใบรับรอง ส่งผ่านอินพุตมาตรฐาน ไม่ได้อยู่ในอาร์กิวเมนต์ log หรือฐานข้อมูล
- การเปลี่ยนแปลงทุกอย่างบนเครื่องเป็นแผนที่มีหลายขั้นตอน ค่าเริ่มต้นจะแสดงให้ดูเท่านั้น และจะทำงานจริงเมื่อใช้ `-apply` หาก `nginx -t` หรือขั้นตอนใดล้มเหลว ไฟล์เดิมจะถูกคืนกลับ
- nginx ถูกล็อกไว้ที่ 1.30.9 บนทุกระบบปฏิบัติการ (ดาวน์โหลดจาก nginx.org และล็อกด้วย `apt-mark hold` หรือ `dnf versionlock`) ดังนั้น `apt upgrade` หรือ `dnf upgrade` จะไม่ทำให้โมดูลที่คอมไพล์สำหรับเวอร์ชันนั้นใช้งานไม่ได้ ([mpn-packages](https://github.com/marixdev/mpn-packages)) ไฟล์ทุกไฟล์ที่ดาวน์โหลดจะถูกเทียบกับค่า SHA-256 ที่เขียนไว้ในซอร์สโค้ด และรุ่นของ Node.js ต้องมีลายเซ็นที่ถูกต้องของผู้เผยแพร่ Node.js ด้วย
- ข้อมูลของแผงควบคุมเก็บอยู่ใน SQLite ที่ `/var/lib/mpn/mpn.db` โหมด 0600

## repo ที่เกี่ยวข้อง

แผงควบคุมดาวน์โหลดส่วนประกอบเหล่านี้จากหน้ารุ่นของแต่ละ repo และตรวจสอบค่า SHA-256 ที่ฝังไว้ในซอร์สโค้ด:

| Repo | แผงควบคุมใช้สำหรับ | ฝังค่าไว้ที่ |
|---|---|---|
| [marixdev/mpn-mail](https://github.com/marixdev/mpn-mail) | เว็บเมลที่ `/webmail/` (lilmail ที่ปรับแต่งแล้ว) | `internal/mail/webmail.go` |
| [marixdev/mpn-packages](https://github.com/marixdev/mpn-packages) | โมดูล PageSpeed และ ModSecurity ที่คอมไพล์สำหรับ nginx 1.30.9, PHP 5.6 และ 7.0 ถึง 7.3, และ OWASP CRS สำหรับ AlmaLinux, Rocky Linux, CentOS Stream | `internal/installer/nginx.go`, `internal/installer/el.go` |

## คำสั่งในเทอร์มินัล

```
mpn version | update | tune | plan | site | db | backup | cron | firewall | security | panel | cloud | app | wp | mail | services | root | web
```

เพิ่ม `-h` ต่อท้ายคำสั่งย่อยเพื่อดูตัวเลือก (flags) คำสั่งที่เปลี่ยนแปลงเครื่องจะแสดงเพียงสิ่งที่จะทำ เว้นแต่จะใส่ `-apply` ลืมรหัสผ่าน ใช้ `mpn web passwd` ทำแอปยืนยันตัวตนหาย ใช้ `mpn web 2fa-off`

| รายการ | ที่อยู่ |
|---|---|
| ไฟล์โปรแกรม | `/usr/local/bin/mpn` และ `/usr/local/bin/mpn-cloud` (โปรแกรมเดียวกันที่มี rclone สำหรับคัดลอกออกนอกเซิร์ฟเวอร์) |
| ฐานข้อมูลของแผงควบคุม | `/var/lib/mpn/mpn.db` |
| ใบรับรองของแต่ละไซต์ | `/etc/mpn/certs/<site>/` |
| log ของ nginx ของแต่ละไซต์ | `/var/log/mpn/sites/<site>/` |
| ไฟล์สำรองข้อมูล | `/var/backups/mpn/<site>/<time>/` |
| กุญแจลงลายมือชื่อการสำรองข้อมูล | `/etc/mpn/backup.key` |
| บริการ | `mpn-root`, `mpn-web.socket`, `mpn-web`, `mpn-renew.timer`, `mpn-backup.timer` |

## การ build จากซอร์สโค้ด

ต้องใช้ Go 1.27 ขึ้นไป:

```sh
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -o mpn ./cmd/mpn
```

รันเทสต์ด้วย `go test ./...` CI จะรัน gofmt, vet, เทสต์ และ govulncheck ทุกครั้งที่ push ([ci.yml](../.github/workflows/ci.yml)) รุ่นที่เผยแพร่จะถูก build และลงลายมือชื่อโดย GitHub Actions เมื่อมีการ push tag `v*` ([release.yml](../.github/workflows/release.yml)) และหมายเหตุของรุ่นนั้นดึงมาจากส่วนของเวอร์ชันนั้นใน [CHANGELOG.md](../CHANGELOG.md) หลังแก้ไข template ใน `internal/web` ให้สร้าง CSS ใหม่ด้วย Tailwind v4: `tailwindcss -i assets/input.css -o assets/app.css --minify` ตัวแก้ไขโค้ด CodeMirror ถูก build ในโฟลเดอร์ `tools/editor`

## ลิขสิทธิ์

Mini Panel เผยแพร่ภายใต้ [GNU General Public License v3.0](../LICENSE) ไลบรารีของบุคคลที่สามและลิขสิทธิ์ของแต่ละไลบรารีอยู่ใน [NOTICE](../NOTICE)
