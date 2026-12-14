package web

func init() {
	for k, v := range map[string]string{
		"kind.go":      "Go / binary Linux",
		"new.desc.go":  "Chạy ứng dụng HTTP viết bằng Go hoặc binary Linux khác dưới dạng dịch vụ website.",
		"new.go.entry": "Đường dẫn đến tệp thực thi trong thư mục website. Ứng dụng lắng nghe trên 127.0.0.1 theo biến môi trường PORT.",
		"go.run.hint":  "Tải tệp thực thi Linux qua Trình quản lý tệp, cấp quyền chạy cho tài khoản website rồi áp dụng để khởi động dịch vụ.",
	} {
		vi[k] = v
	}
}
