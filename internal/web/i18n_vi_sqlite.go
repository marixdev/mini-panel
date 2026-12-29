package web

func init() {
	for k, v := range map[string]string{
		"sqlite.note":         "Cơ sở dữ liệu SQLite được lưu ngoài thư mục web công khai và được đưa vào các bản sao lưu mới có chữ ký. Chưa hỗ trợ chỉnh sửa bằng trình duyệt.",
		"sqlite.restore.new":  "ID cơ sở dữ liệu mới",
		"sqlite.confirm.site": "Xác nhận tên website",
	} {
		vi[k] = v
	}
}
