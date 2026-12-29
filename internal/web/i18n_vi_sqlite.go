package web

func init() {
	for k, v := range map[string]string{
		"page.sqlitebrowse":     "SQLite",
		"sqlite.browser.open":   "Xem dữ liệu",
		"sqlite.browser.note":   "Chỉ đọc: tối đa 50 bảng, 20 cột và 20 dòng. Giá trị dài được rút gọn.",
		"sqlite.browser.tables": "Các bảng",
		"sqlite.browser.error":  "Không thể mở bản xem trước SQLite này.",
		"sqlite.note":           "Cơ sở dữ liệu SQLite được lưu ngoài thư mục web công khai và được đưa vào các bản sao lưu mới có chữ ký. Chưa hỗ trợ chỉnh sửa bằng trình duyệt.",
		"sqlite.restore.new":    "ID cơ sở dữ liệu mới",
		"sqlite.confirm.site":   "Xác nhận tên website",
	} {
		vi[k] = v
	}
}
