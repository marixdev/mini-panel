package web

func init() {
	for k, v := range map[string]string{
		"page.sqlitebrowse":       "SQLite",
		"sqlite.browser.open":     "Quản lý",
		"sqlite.browser.note":     "Chọn ô có liên kết để sửa giá trị. Xem trước tối đa 50 bảng, 20 cột và 20 dòng; giá trị dài được rút gọn.",
		"sqlite.browser.tables":   "Các bảng",
		"sqlite.browser.error":    "Không thể mở bản xem trước SQLite này.",
		"sqlite.note":             "Cơ sở dữ liệu SQLite được lưu riêng tư ngoài thư mục web công khai và có trong bản sao lưu mới có chữ ký.",
		"sqlite.restore.new":      "ID cơ sở dữ liệu mới",
		"sqlite.confirm.site":     "Xác nhận tên website",
		"sqlite.path":             "Đường dẫn cơ sở dữ liệu",
		"sqlite.path.copy":        "Sao chép đường dẫn",
		"sqlite.unavailable":      "Hãy cài đặt SQLite trong mục Dịch vụ trước.",
		"sqlite.remove.warn":      "Xóa vĩnh viễn tệp cơ sở dữ liệu. Hãy dừng ứng dụng đang sử dụng, đóng kết nối và sao lưu trước. Không thể xóa khi còn tệp journal hoặc WAL.",
		"sqlite.edit":             "Lưu thay đổi",
		"sqlite.value":            "Giá trị",
		"sqlite.edit.unsupported": "Không thể sửa ô này (dữ liệu nhị phân, cột được tạo tự động hoặc giá trị vượt quá 4096 byte).",
		"sqlite.edit.error":       "Không thể lưu thay đổi. Dữ liệu có thể đã thay đổi; hãy tải lại và thử lại.",
	} {
		vi[k] = v
	}
}
