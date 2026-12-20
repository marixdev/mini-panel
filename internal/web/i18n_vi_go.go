package web

func init() {
	for k, v := range map[string]string{
		"kind.change":      "Đổi loại website",
		"kind.target":      "Loại website mới",
		"kind.configure":   "Cấu hình",
		"kind.change.hint": "Hãy chuẩn bị tệp ứng dụng trước. Tự động triển khai website tĩnh sẽ tạm dừng khi chuyển sang loại khác.",
		"kind.change.port": "Để trống để dùng socket mặc định hoặc cổng được cấp tự động.",

		"kind.go":      "Go / binary Linux",
		"new.desc.go":  "Chạy ứng dụng HTTP viết bằng Go hoặc binary Linux khác dưới dạng dịch vụ website.",
		"new.go.entry": "Đường dẫn đến tệp thực thi trong thư mục website. Ứng dụng lắng nghe trên 127.0.0.1 theo biến môi trường PORT.",
		"go.run.hint":  "Tải tệp thực thi Linux qua Trình quản lý tệp, cấp quyền chạy cho tài khoản website rồi áp dụng để khởi động dịch vụ.",
	} {
		vi[k] = v
	}
}
