package web

func init() {
	for k, v := range map[string]string{
		"kind.go":           "Go / binary Linux",
		"new.desc.go":       "Chạy ứng dụng HTTP viết bằng Go hoặc binary Linux khác dưới dạng dịch vụ website.",
		"new.go.entry":      "Đường dẫn đến tệp thực thi trong thư mục website. Ứng dụng lắng nghe trên 127.0.0.1 theo biến môi trường PORT.",
		"go.run.hint":       "Tải tệp thực thi Linux qua Trình quản lý tệp, cấp quyền chạy cho tài khoản website rồi áp dụng để khởi động dịch vụ.",
		"page.benix":        "Benix",
		"benix.intro":       "Cài Benix %s từ GitHub với website và API dùng chung một tên miền.",
		"benix.deploy":      "Triển khai Benix",
		"benix.apply":       "Áp dụng và khởi động lại",
		"benix.empty":       "Chưa cấu hình website Benix.",
		"benix.dns":         "Trỏ tên miền về máy chủ này rồi cấp chứng chỉ trong tab SSL của website.",
		"benix.benchmark":   "Kiểm tra hiệu năng VPS",
		"benix.local":       "Đo CPU, RAM và ổ đĩa trên VPS này. Kết quả chỉ nằm trong phiên hiện tại trong 30 phút cho đến khi bạn chọn công khai.",
		"benix.run":         "Chạy benchmark",
		"benix.metric":      "Chỉ số",
		"benix.value":       "Kết quả",
		"benix.public":      "Xem báo cáo công khai",
		"benix.publish":     "Công khai kết quả",
		"benix.needs.https": "Triển khai Benix và bật HTTPS để công khai kết quả này.",
		"benix.expired":     "Kết quả đã hết hạn, bị thay thế hoặc đang được công khai.",
	} {
		vi[k] = v
	}
}
